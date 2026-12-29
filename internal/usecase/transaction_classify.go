package usecase

import (
	"strings"
	"unicode/utf8"

	"github.com/Jaruvat303/cashlog/internal/domain"
)

// matchesOwnerAlias เช็คว่าชื่อจากสลิปตรงกับเจ้าของบัญชี (OWNER_NAME_ALIASES) หรือไม่
// เทียบแบบไม่สนตัวพิมพ์เล็ก-ใหญ่ และยอมรับ partial match (ชื่อจากสลิปมี alias เป็น substring)
func matchesOwnerAlias(name string, ownerAliases []string) bool {
	if name == "" {
		return false
	}

	lowerName := strings.ToLower(name)
	for _, alias := range ownerAliases {
		if alias == "" {
			continue
		}
		if strings.Contains(lowerName, strings.ToLower(alias)) {
			return true
		}
	}

	return false
}

// classifyTransactionType จำแนกประเภทธุรกรรมจากชื่อผู้ส่ง/ผู้รับบนสลิปเทียบกับ OWNER_NAME_ALIASES (BR-1)
//
// 4 branch ตาม Decision #26:
//  1. sender ตรงเจ้าของ + receiver ไม่ตรง -> expense
//  2. receiver ตรงเจ้าของ + sender ไม่ตรง -> income
//  3. ทั้งคู่ตรงเจ้าของ -> transfer
//  4. ไม่ตรงทั้งคู่ -> expense (fallback)
func classifyTransactionType(senderName, receiverName string, ownerAliases []string) string {
	senderIsOwner := matchesOwnerAlias(senderName, ownerAliases)
	receiverIsOwner := matchesOwnerAlias(receiverName, ownerAliases)

	switch {
	case senderIsOwner && receiverIsOwner:
		return domain.TransactionTypeTransfer
	case receiverIsOwner && !senderIsOwner:
		return domain.TransactionTypeIncome
	default:
		// ครอบคลุมทั้ง branch 1 (sender=owner, receiver!=owner) และ branch 4 (ไม่ตรงทั้งคู่)
		return domain.TransactionTypeExpense
	}
}

// matchAccountByKeyword จับคู่ app_name จากสลิปกับ MatchingKeywords ของบัญชีที่ active อยู่ (BR-2)
//
// เทียบแบบไม่สนตัวพิมพ์เล็ก-ใหญ่ + partial match (app_name มี keyword เป็น substring)
// ถ้ามีหลาย keyword match พร้อมกัน เลือก keyword ที่ยาว/เจาะจงที่สุดโดยวัดจำนวนตัวอักษรจริง (UTF-8 runes)
// เพื่อไม่ให้ภาษาไทย (3 bytes/char) ชนะภาษาอังกฤษที่ยาวกว่าอย่างไม่ตั้งใจ
// ไม่มี match คืนค่า nil (nullable, ปล่อยให้ user PATCH เอง ตาม Decision #18)
func matchAccountByKeyword(appName string, activeAccounts []domain.Account) *int64 {
	return matchAccountByKeywordExcluding(appName, activeAccounts, nil)
}

// matchAccountByKeywordExcluding ทำงานเหมือน matchAccountByKeyword แต่ข้ามบัญชีที่ตรงกับ excludeID
// ใช้สำหรับจับคู่บัญชีปลายทางของ Transfer เพื่อรับประกันว่า from_account_id != to_account_id เสมอ
func matchAccountByKeywordExcluding(appName string, activeAccounts []domain.Account, excludeID *int64) *int64 {
	if appName == "" {
		return nil
	}

	lowerAppName := strings.ToLower(appName)

	var matchedID *int64
	bestKeywordRunes := 0

	for _, acc := range activeAccounts {
		if excludeID != nil && acc.ID == *excludeID {
			continue
		}
		for _, keyword := range acc.MatchingKeywords {
			if keyword == "" {
				continue
			}
			if !strings.Contains(lowerAppName, strings.ToLower(keyword)) {
				continue
			}
			keywordRunes := utf8.RuneCountInString(keyword)
			if keywordRunes > bestKeywordRunes {
				bestKeywordRunes = keywordRunes
				id := acc.ID
				matchedID = &id
			}
		}
	}

	return matchedID
}

// findAccountByID ค้นหาบัญชีจาก slice activeAccounts ตาม ID
func findAccountByID(id int64, activeAccounts []domain.Account) *domain.Account {
	for i := range activeAccounts {
		if activeAccounts[i].ID == id {
			return &activeAccounts[i]
		}
	}
	return nil
}

// accountMatchesIdentity ตรวจสอบว่าบัญชีมีชื่อหรือ matching_keywords ตรงกับคำบ่งชี้ที่ระบุหรือไม่
func accountMatchesIdentity(acc *domain.Account, hints ...string) bool {
	if acc == nil {
		return false
	}

	lowerName := strings.ToLower(acc.Name)
	for _, hint := range hints {
		lowerHint := strings.ToLower(hint)
		if strings.Contains(lowerName, lowerHint) {
			return true
		}
		for _, kw := range acc.MatchingKeywords {
			if strings.Contains(strings.ToLower(kw), lowerHint) {
				return true
			}
		}
	}
	return false
}

// resolveSlipAccounts จับคู่บัญชี (account_id หรือ from_account_id/to_account_id) สำหรับสลิป auto-scan
//
// กฎการจับคู่ตามประเภทธุรกรรม:
//   - expense: จับคู่ account_id จาก app_name (บัญชีต้นทางที่ตัดเงิน)
//   - income:  จับคู่ account_id จาก destination_app_name ก่อน (ธนาคาร/บัญชีรับเงินจริง เช่น SCB หรือ Dime! FCD ขาขาย),
//     ถ้า destination_app_name ว่างให้ลอง app_name, และถ้ายังหาไม่เจอให้ fallback ไปยัง SCB (บัญชีรับเงินหลักจากภายนอก)
//   - transfer: จับคู่ from_account_id จาก app_name และ to_account_id จาก destination_app_name (ไม่ซ้ำ from)
//     หากยังจับคู่ไม่ครบ ใช้เส้นทางโอนมาตรฐานเป็น fallback:
//     SCB -> Dime Save, Dime Save -> Dime FCD (และกรณีรู้แค่ปลายทาง Dime FCD -> ต้นทางคือ Dime Save)
func resolveSlipAccounts(
	txType string,
	appName string,
	destinationAppName string,
	activeAccounts []domain.Account,
) (accountID, fromAccountID, toAccountID *int64) {
	switch txType {
	case domain.TransactionTypeTransfer:
		fromAccountID = matchAccountByKeyword(appName, activeAccounts)
		toAccountID = matchAccountByKeywordExcluding(destinationAppName, activeAccounts, fromAccountID)

		// Default transfer route fallback เฉพาะกรณีสลิปอ่านอีกฝั่งไม่ออก
		if fromAccountID != nil && toAccountID == nil {
			fromAcc := findAccountByID(*fromAccountID, activeAccounts)
			switch {
			case accountMatchesIdentity(fromAcc, "scb", "ไทยพาณิชย์"):
				toAccountID = matchAccountByKeywordExcluding("Dime! Save", activeAccounts, fromAccountID)
			case accountMatchesIdentity(fromAcc, "dime! save", "dime save"):
				toAccountID = matchAccountByKeywordExcluding("Dime! FCD", activeAccounts, fromAccountID)
			}
		} else if fromAccountID == nil && toAccountID != nil {
			toAcc := findAccountByID(*toAccountID, activeAccounts)
			if accountMatchesIdentity(toAcc, "dime! fcd", "dime fcd") {
				fromAccountID = matchAccountByKeywordExcluding("Dime! Save", activeAccounts, toAccountID)
			}
		}

		// ป้องกันกรณี from == to โดยเด็ดขาด
		if fromAccountID != nil && toAccountID != nil && *fromAccountID == *toAccountID {
			toAccountID = nil
		}
		return nil, fromAccountID, toAccountID

	case domain.TransactionTypeIncome:
		// 1. ยึดบัญชี/ธนาคารปลายทางที่รับเงินจริงเป็นหลัก (เช่น เพื่อนโอนจาก K PLUS เข้า SCB หรือ Dime! ขาขายเข้า Dime! FCD)
		accountID = matchAccountByKeyword(destinationAppName, activeAccounts)
		// 2. ถ้าสลิปไม่ได้ระบุ destination_app_name ลองดู app_name (เช่น Dime! ขาขายที่ใส่บัญชีรับเงินใน app_name)
		if accountID == nil && destinationAppName == "" {
			accountID = matchAccountByKeyword(appName, activeAccounts)
		}
		// 3. Fallback: เงินเข้าจากภายนอกส่วนใหญ่เข้าบัญชี SCB
		if accountID == nil {
			accountID = matchAccountByKeyword("SCB", activeAccounts)
		}
		return accountID, nil, nil

	default:
		// expense: หักจากบัญชีต้นทางตาม app_name
		accountID = matchAccountByKeyword(appName, activeAccounts)
		return accountID, nil, nil
	}
}
