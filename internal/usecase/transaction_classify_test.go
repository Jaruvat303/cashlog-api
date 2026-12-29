package usecase

import (
	"testing"

	"github.com/Jaruvat303/cashlog/internal/domain"
	"github.com/stretchr/testify/assert"
)

// TestClassifyTransactionType ทดสอบ BR-1 (auto-classify) ครบ 4 branch ตาม Decision #26
func TestClassifyTransactionType(t *testing.T) {
	ownerAliases := []string{"jaruvat", "จารุวัฒน์"}

	tests := []struct {
		name         string
		senderName   string
		receiverName string
		ownerAliases []string
		expected     string
	}{
		{
			name:         "1. Branch 1: sender ตรงเจ้าของ + receiver ไม่ตรง -> expense",
			senderName:   "Jaruvat Seesuwan",
			receiverName: "ร้านข้าวมันไก่ป้าใจ",
			ownerAliases: ownerAliases,
			expected:     domain.TransactionTypeExpense,
		},
		{
			name:         "2. Branch 2: receiver ตรงเจ้าของ + sender ไม่ตรง -> income",
			senderName:   "ร้านกาแฟ",
			receiverName: "นายจารุวัฒน์ ส.",
			ownerAliases: ownerAliases,
			expected:     domain.TransactionTypeIncome,
		},
		{
			name:         "3. Branch 3: ทั้งคู่ตรงเจ้าของ -> transfer",
			senderName:   "Jaruvat S.",
			receiverName: "จารุวัฒน์ ส.",
			ownerAliases: ownerAliases,
			expected:     domain.TransactionTypeTransfer,
		},
		{
			name:         "4. Branch 4: ไม่ตรงทั้งคู่ -> expense (fallback)",
			senderName:   "ร้านค้า A",
			receiverName: "ร้านค้า B",
			ownerAliases: ownerAliases,
			expected:     domain.TransactionTypeExpense,
		},
		{
			name:         "5. Case-insensitive: sender ตัวพิมพ์ใหญ่ล้วนยังต้อง match",
			senderName:   "JARUVAT SEESUWAN",
			receiverName: "ร้านค้า B",
			ownerAliases: ownerAliases,
			expected:     domain.TransactionTypeExpense,
		},
		{
			name:         "6. Partial match: alias เป็น substring ของชื่อเต็มบนสลิป",
			senderName:   "Mr. Jaruvat Seesuwan (Silver)",
			receiverName: "ร้านค้า B",
			ownerAliases: ownerAliases,
			expected:     domain.TransactionTypeExpense,
		},
		{
			name:         "7. ชื่อว่างทั้งคู่ -> expense (fallback, ไม่ crash)",
			senderName:   "",
			receiverName: "",
			ownerAliases: ownerAliases,
			expected:     domain.TransactionTypeExpense,
		},
		{
			name:         "8. ไม่มี OWNER_NAME_ALIASES เลย -> expense (fallback) แม้ชื่อจะดูเหมือนเจ้าของ",
			senderName:   "Jaruvat Seesuwan",
			receiverName: "ร้านค้า B",
			ownerAliases: []string{},
			expected:     domain.TransactionTypeExpense,
		},
		{
			name:         "9. alias ว่างปนอยู่ในลิสต์ ต้องข้ามไปไม่ crash และ match ตัวอื่นได้ปกติ",
			senderName:   "จารุวัฒน์ ส.",
			receiverName: "ร้านค้า B",
			ownerAliases: []string{"", "จารุวัฒน์"},
			expected:     domain.TransactionTypeExpense,
		},
		{
			name:         "10. Dime! ซื้อหุ้น/ทองคำ: sender=เจ้าของ, receiver=ชื่อสินทรัพย์ -> expense (ไม่ใช่ transfer)",
			senderName:   "นายจารุวัฒน์ ส.",
			receiverName: "MTS-GOLD",
			ownerAliases: ownerAliases,
			expected:     domain.TransactionTypeExpense,
		},
		{
			name:         "11. Dime! ขายหุ้น/DR: sender=ชื่อสินทรัพย์, receiver=เจ้าของ -> income",
			senderName:   "TSM",
			receiverName: "Jaruvat Seesuwan",
			ownerAliases: ownerAliases,
			expected:     domain.TransactionTypeIncome,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := classifyTransactionType(tt.senderName, tt.receiverName, tt.ownerAliases)
			assert.Equal(t, tt.expected, result)
		})
	}
}

// TestMatchAccountByKeyword ทดสอบ BR-2 (auto-match account) รวม conflict resolution ตาม Decision #5
func TestMatchAccountByKeyword(t *testing.T) {
	ptr := func(id int64) *int64 { return &id }

	activeAccounts := []domain.Account{
		{ID: 1, MatchingKeywords: domain.StringSlice{"SCB", "ไทยพาณิชย์"}},
		{ID: 2, MatchingKeywords: domain.StringSlice{"SCB EASY"}},
		{ID: 3, MatchingKeywords: domain.StringSlice{"", "Dime", "Dime! Save"}},
		{ID: 4, MatchingKeywords: domain.StringSlice{"Dime! FCD", "Dime FCD"}},
		{ID: 5, MatchingKeywords: domain.StringSlice{"Dime! USD", "Dime USD"}},
	}

	tests := []struct {
		name           string
		appName        string
		activeAccounts []domain.Account
		expected       *int64
	}{
		{
			name:           "1. app_name ว่าง -> ไม่ match (nil)",
			appName:        "",
			activeAccounts: activeAccounts,
			expected:       nil,
		},
		{
			name:           "2. ไม่มี keyword ไหน match เลย -> nil",
			appName:        "K PLUS",
			activeAccounts: activeAccounts,
			expected:       nil,
		},
		{
			name:           "3. match ตรงตัว keyword เดียว -> คืน account ID นั้น",
			appName:        "SCB",
			activeAccounts: activeAccounts,
			expected:       ptr(1),
		},
		{
			name:           "4. Conflict: 2 บัญชี match พร้อมกัน -> เลือก keyword ที่ยาว/เจาะจงที่สุด (Decision #5)",
			appName:        "SCB EASY",
			activeAccounts: activeAccounts,
			expected:       ptr(2), // "SCB EASY" (8 ตัวอักษร) ยาวกว่า "SCB" (3 ตัวอักษร) ของบัญชี 1
		},
		{
			name:           "5. Case-insensitive + partial match",
			appName:        "เปิดแอป scb easy บนมือถือ",
			activeAccounts: activeAccounts,
			expected:       ptr(2),
		},
		{
			name:           "6. keyword ว่างในลิสต์ต้องถูกข้าม ไม่ crash และ match keyword อื่นในบัญชีเดียวกันได้ปกติ",
			appName:        "Dime",
			activeAccounts: activeAccounts,
			expected:       ptr(3),
		},
		{
			name:           "7. ไม่มีบัญชี active เลย -> nil",
			appName:        "SCB",
			activeAccounts: []domain.Account{},
			expected:       nil,
		},
		{
			name:           "8. Dime! FCD - USD ชนะ Dime ทั่วไปเพราะ keyword ยาวกว่า (Phase A0)",
			appName:        "Dime! FCD - USD",
			activeAccounts: activeAccounts,
			expected:       ptr(4),
		},
		{
			name:           "9. Dime! USD ชนะ Dime ทั่วไปเพราะ keyword ยาวกว่า (Phase A0)",
			appName:        "Dime! USD",
			activeAccounts: activeAccounts,
			expected:       ptr(5),
		},
		{
			name:           "10. Dime! Save จับคู่บัญชี Dime Save (สลิปทองคำ/DR)",
			appName:        "Dime! Save",
			activeAccounts: activeAccounts,
			expected:       ptr(3),
		},
		{
			name:    "11. วัดความยาวด้วยจำนวนตัวอักษร (UTF-8 runes) ไม่ใช่ bytes: ภาษาอังกฤษ 8 ตัวอักษรต้องชนะไทย 5 ตัวอักษร (15 bytes)",
			appName: "SCB EASY กสิกร",
			activeAccounts: []domain.Account{
				{ID: 10, MatchingKeywords: domain.StringSlice{"กสิกร"}},    // 5 runes (15 bytes)
				{ID: 20, MatchingKeywords: domain.StringSlice{"SCB EASY"}}, // 8 runes (8 bytes)
			},
			expected: ptr(20),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := matchAccountByKeyword(tt.appName, tt.activeAccounts)
			if tt.expected == nil {
				assert.Nil(t, result)
			} else {
				if assert.NotNil(t, result) {
					assert.Equal(t, *tt.expected, *result)
				}
			}
		})
	}
}

func TestResolveSlipAccounts(t *testing.T) {
	ptr := func(id int64) *int64 { return &id }

	standardAccounts := []domain.Account{
		{ID: 1, Name: "SCB", MatchingKeywords: domain.StringSlice{"SCB EASY", "SCB", "ไทยพาณิชย์"}, IsActive: true},
		{ID: 2, Name: "Dime Save", MatchingKeywords: domain.StringSlice{"Dime! Save", "Dime Save", "Dime", "KKP", "เกียรตินาคินภัทร"}, IsActive: true},
		{ID: 3, Name: "Dime FCD", MatchingKeywords: domain.StringSlice{"Dime! FCD", "Dime FCD", "FCD"}, IsActive: true},
		{ID: 4, Name: "Dime USD", MatchingKeywords: domain.StringSlice{"Dime! USD", "Dime USD"}, IsActive: true},
	}

	tests := []struct {
		name               string
		txType             string
		appName            string
		destinationAppName string
		activeAccounts     []domain.Account
		wantAccountID      *int64
		wantFromID         *int64
		wantToID           *int64
	}{
		{
			name:               "1. Expense: SCB จ่ายร้านค้า -> account_id = SCB",
			txType:             domain.TransactionTypeExpense,
			appName:            "SCB EASY",
			destinationAppName: "",
			activeAccounts:     standardAccounts,
			wantAccountID:      ptr(1),
		},
		{
			name:               "2. Transfer: SCB -> KKP (ระบุ destination บนสลิป) -> from=SCB, to=Dime Save",
			txType:             domain.TransactionTypeTransfer,
			appName:            "SCB EASY",
			destinationAppName: "เกียรตินาคินภัทร",
			activeAccounts:     standardAccounts,
			wantFromID:         ptr(1),
			wantToID:           ptr(2),
		},
		{
			name:               "3. Transfer: SCB -> (สลิปไม่เห็นปลายทาง) -> fallback to=Dime Save",
			txType:             domain.TransactionTypeTransfer,
			appName:            "SCB EASY",
			destinationAppName: "",
			activeAccounts:     standardAccounts,
			wantFromID:         ptr(1),
			wantToID:           ptr(2),
		},
		{
			name:               "4. Transfer: ใบเสร็จแลกเงิน Dime Save -> Dime FCD (มี destination) -> from=Dime Save, to=Dime FCD",
			txType:             domain.TransactionTypeTransfer,
			appName:            "Dime! Save",
			destinationAppName: "Dime! FCD - USD",
			activeAccounts:     standardAccounts,
			wantFromID:         ptr(2),
			wantToID:           ptr(3),
		},
		{
			name:               "5. Transfer: ใบเสร็จแลกเงิน Dime Save -> (ไม่มี destination) -> fallback to=Dime FCD",
			txType:             domain.TransactionTypeTransfer,
			appName:            "Dime! Save",
			destinationAppName: "",
			activeAccounts:     standardAccounts,
			wantFromID:         ptr(2),
			wantToID:           ptr(3),
		},
		{
			name:               "6. Transfer: ใบเสร็จแลกเงิน อ่านได้แค่ปลายทาง Dime FCD -> fallback from=Dime Save",
			txType:             domain.TransactionTypeTransfer,
			appName:            "",
			destinationAppName: "Dime! FCD - USD",
			activeAccounts:     standardAccounts,
			wantFromID:         ptr(2),
			wantToID:           ptr(3),
		},
		{
			name:               "7. Transfer: ถอน Dime Save -> SCB (ระบุปลายทาง SCB ชัดเจน) -> ไม่โดน fallback เป็น Dime FCD ทับ",
			txType:             domain.TransactionTypeTransfer,
			appName:            "Dime! Save",
			destinationAppName: "ไทยพาณิชย์",
			activeAccounts:     standardAccounts,
			wantFromID:         ptr(2),
			wantToID:           ptr(1),
		},
		{
			name:               "8. Transfer: Dime FCD -> Dime USD -> from=Dime FCD, to=Dime USD",
			txType:             domain.TransactionTypeTransfer,
			appName:            "Dime! FCD - USD",
			destinationAppName: "Dime! USD",
			activeAccounts:     standardAccounts,
			wantFromID:         ptr(3),
			wantToID:           ptr(4),
		},
		{
			name:               "9. Income: เงินเข้าจาก K PLUS -> SCB (มี destination) -> account_id = SCB",
			txType:             domain.TransactionTypeIncome,
			appName:            "K PLUS",
			destinationAppName: "ไทยพาณิชย์",
			activeAccounts:     standardAccounts,
			wantAccountID:      ptr(1),
		},
		{
			name:               "10. Income: เงินเข้าจาก K PLUS (ไม่เห็นปลายทาง) -> fallback เป็น SCB",
			txType:             domain.TransactionTypeIncome,
			appName:            "K PLUS",
			destinationAppName: "",
			activeAccounts:     standardAccounts,
			wantAccountID:      ptr(1),
		},
		{
			name:               "11. Income: ขายหุ้นสหรัฐบน Dime! (บัญชีรับเงิน Dime! FCD - USD) -> account_id = Dime FCD",
			txType:             domain.TransactionTypeIncome,
			appName:            "Dime! FCD - USD",
			destinationAppName: "Dime! FCD - USD",
			activeAccounts:     standardAccounts,
			wantAccountID:      ptr(3),
		},
		{
			name:               "12. Income: ขายหุ้นสหรัฐบน Dime! (ใส่ใน app_name อย่างเดียว) -> account_id = Dime FCD",
			txType:             domain.TransactionTypeIncome,
			appName:            "Dime! FCD - USD",
			destinationAppName: "",
			activeAccounts:     standardAccounts,
			wantAccountID:      ptr(3),
		},
		{
			name:               "13. Income: ไม่มีบัญชีในระบบเลย -> nil ไม่ crash",
			txType:             domain.TransactionTypeIncome,
			appName:            "K PLUS",
			destinationAppName: "",
			activeAccounts:     []domain.Account{},
			wantAccountID:      nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotAcc, gotFrom, gotTo := resolveSlipAccounts(tt.txType, tt.appName, tt.destinationAppName, tt.activeAccounts)
			assert.Equal(t, tt.wantAccountID, gotAcc)
			assert.Equal(t, tt.wantFromID, gotFrom)
			assert.Equal(t, tt.wantToID, gotTo)
		})
	}
}
