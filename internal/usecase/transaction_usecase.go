package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/Jaruvat303/cashlog/internal/domain"
	"github.com/Jaruvat303/cashlog/pkg/logger"
	"github.com/Jaruvat303/cashlog/pkg/timeutil"
	"go.uber.org/zap"
)

const slipInFlightLockTTL = 60 * time.Second

type transactionUsecase struct {
	txRepo           domain.TransactionRepository
	cacheRepo        domain.CacheRepository
	geminiRepo       domain.GeminiSlipRepository
	accountRepo      domain.AccountRepo
	categoryRepo     domain.CategoryRepo
	fxProvider       domain.ExchangeRateProvider
	ownerNameAliases []string
	log              logger.Logger
}

// validateCategoryType เช็คว่า Category.Type ของ categoryID ตรงกับ transactionType ของธุรกรรมเอง
// ใช้บังคับทั้งตอนสร้างและแก้ไขธุรกรรม เพื่อปิดช่องที่ category ผิดประเภทหลุดเข้ามาได้ (Ticket 03)
func (t *transactionUsecase) validateCategoryType(ctx context.Context, categoryID int64, transactionType string) error {
	category, err := t.categoryRepo.GetByID(ctx, uint(categoryID))
	if err != nil {
		return err
	}
	if category.Type != transactionType {
		return domain.ErrCategoryTypeMismatch
	}
	return nil
}

// Delete implements [domain.TransactionUsecase].
func (t *transactionUsecase) DeleteTransaction(ctx context.Context, id uint) error {
	// ดึง Logger จาก Context ถ้าไม่ม
	log := logger.Ctx(ctx)
	if log == nil {
		// ให้หันไปใช้ Logger ตัวที่สืบทอดมาจาก Constructor แทน ป้องกันแอปพัง (Panic)
		log = t.log
	}

	// ค้นหาข้อมูลเก่า เพื่อส่องดูชื่อไฟล์รูปภาพและช่วงเวลาวันที่
	tx, err := t.txRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	// สั่งลบข้อมูลออกจากฐานข้อมูล
	if err := t.txRepo.Delete(ctx, id); err != nil {
		return err
	}

	// ลบ cache ข้อมูลรายเดือนและรายปีออก
	periodKey := fmt.Sprintf("summary:monthly:%d-%02d", tx.TransactionDate.Year(), tx.TransactionDate.Month())
	if err := t.cacheRepo.InvalidateCache(ctx, periodKey); err != nil {
		log.Warn("failed to delete cache from redis ",
			zap.Error(err),
			zap.String("cache_key", periodKey),
		)
	}
	periodYearKey := fmt.Sprintf("summary:yearly:%d", tx.TransactionDate.Year())
	if err := t.cacheRepo.InvalidateCache(ctx, periodYearKey); err != nil {
		log.Warn("failed to delete cache from redis ",
			zap.Error(err),
			zap.String("cache_key", periodYearKey),
		)
	}

	return nil
}

// UpdateTransaction implements [domain.TransactionUsecase].
func (t *transactionUsecase) UpdateTransaction(ctx context.Context, id uint, input domain.UpdateTransactionParam) (*domain.Transaction, error) {
	log := logger.Ctx(ctx)
	if log == nil {
		// ให้หันไปใช้ Logger ตัวที่สืบทอดมาจาก Constructor แทน ป้องกันแอปพัง (Panic)
		log = t.log
	}

	// ตรวจสอบข้อมูลก่อนแก้ไข
	tx, err := t.txRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// บันทึกค่าเวลาเดือนและปีเก่าไว้ก่อนนำไปคำนวณ เพื่อใช้ถล่มแคชกรณีผู้ใช้เปลี่ยนวันที่ข้ามเดือน
	oldYear, oldMonth := tx.TransactionDate.Year(), tx.TransactionDate.Month()

	// จัดการ transaction_type conversion ก่อน field อื่นๆ ทั้งหมด (Ticket 04, ADR 0001)
	// field ด้านล่างเช็คความเข้ากันได้กับ tx.TransactionType อยู่แล้ว — ถ้าอัป tx.TransactionType เป็น type ใหม่ตรงนี้ก่อน
	// field application block เดิมของ category_id/account_id/from_account_id/to_account_id จะเช็คกับ type ใหม่ให้เองโดยไม่ต้องเขียนซ้ำ
	if input.TransactionType != nil && *input.TransactionType != tx.TransactionType {
		newType := *input.TransactionType

		switch newType {
		case domain.TransactionTypeTransfer:
			// แปลงเป็น transfer ต้องส่ง from_account_id และ to_account_id มาพร้อมกันในคำขอเดียวกันเสมอ — reject ทันที ไม่ persist อะไรเลย
			if input.FromAccountID == nil || input.ToAccountID == nil {
				return nil, domain.ErrTransferAccountsRequired
			}
			// field ที่ไม่เข้ากับ transfer ถูกเคลียร์อัตโนมัติ
			tx.AccountID = nil
			tx.CategoryID = nil

		case domain.TransactionTypeIncome, domain.TransactionTypeExpense:
			// แปลงเป็น income/expense ต้องมี account_id ที่ใช้ได้ (ใหม่ หรือของเดิมที่ยัง compatible จากก่อนแปลง — มีแต่ income/expense เท่านั้นที่ใช้ account_id)
			if input.AccountID == nil && tx.AccountID == nil {
				return nil, domain.ErrAccountRequiredForConversion
			}
			// field ที่ไม่เข้ากับ income/expense ถูกเคลียร์อัตโนมัติ
			tx.FromAccountID = nil
			tx.ToAccountID = nil
			// category_id เดิม (ถ้ามี) อาจเป็นของ type เก่า (income<->expense สลับกัน) เคลียร์ทิ้งเสมอเพื่อรักษา invariant ของ Ticket 03
			// ถ้า client ส่ง category_id ใหม่มาพร้อมกันในคำขอเดียวกัน field application block ด้านล่างจะ set ค่าใหม่ทับให้เอง
			tx.CategoryID = nil
		}

		tx.TransactionType = newType
	}

	// เอาช่อมูลชุดใหม่เช้าไป
	if input.Amount != nil {
		tx.Amount = *input.Amount
	}

	if input.Note != nil {
		tx.Note = *input.Note
	}

	if input.CategoryID != nil {
		// category_id ห้ามใช้กับธุรกรรม transfer (Decision #21)
		if tx.TransactionType == domain.TransactionTypeTransfer {
			return nil, domain.ErrCategoryNotAllowedForTransfer
		}
		// category_id ต้องมี Category.Type ตรงกับ transaction_type ของธุรกรรมเอง (Ticket 03)
		if err := t.validateCategoryType(ctx, *input.CategoryID, tx.TransactionType); err != nil {
			return nil, err
		}
		tx.CategoryID = input.CategoryID
	}

	if input.AccountID != nil {
		// account_id ใช้ได้เฉพาะธุรกรรมที่ไม่ใช่ transfer (Decision #20)
		if tx.TransactionType == domain.TransactionTypeTransfer {
			return nil, domain.ErrInvalidInput
		}
		account, err := t.accountRepo.GetByID(ctx, uint(*input.AccountID))
		if err != nil {
			return nil, err
		}
		if !account.IsActive {
			return nil, domain.ErrAccountInactive
		}
		tx.AccountID = input.AccountID
	}

	if input.FromAccountID != nil {
		// from_account_id ใช้ได้เฉพาะธุรกรรม transfer เท่านั้น
		if tx.TransactionType != domain.TransactionTypeTransfer {
			return nil, domain.ErrInvalidInput
		}
		fromAccount, err := t.accountRepo.GetByID(ctx, uint(*input.FromAccountID))
		if err != nil {
			return nil, err
		}
		if !fromAccount.IsActive {
			return nil, domain.ErrAccountInactive
		}
		tx.FromAccountID = input.FromAccountID
	}

	if input.ToAccountID != nil {
		// to_account_id ใช้ได้เฉพาะธุรกรรม transfer เท่านั้น — ใช้เติมค่าที่ BR-2 ไม่พยายาม match ตอนสร้าง (Decision #23)
		if tx.TransactionType != domain.TransactionTypeTransfer {
			return nil, domain.ErrInvalidInput
		}
		toAccount, err := t.accountRepo.GetByID(ctx, uint(*input.ToAccountID))
		if err != nil {
			return nil, err
		}
		if !toAccount.IsActive {
			return nil, domain.ErrAccountInactive
		}
		tx.ToAccountID = input.ToAccountID
	}

	// ตรวจสอบว่า from_account_id ไม่เท่ากับ to_account_id หลังจาก apply การแก้ไขแล้ว (Decision #4)
	if tx.FromAccountID != nil && tx.ToAccountID != nil && *tx.FromAccountID == *tx.ToAccountID {
		return nil, domain.ErrTransferSameAccount
	}

	if input.TransactionDate != nil {
		tx.TransactionDate = *input.TransactionDate
	}

	// สั่ง update
	if err := t.txRepo.Update(ctx, tx); err != nil {
		return nil, err
	}

	// ทุบแคชของเดือนเก่าและปีเก่าที่เคยบันทึกไว้
	oldPeriodKey := fmt.Sprintf("summary:monthly:%d-%02d", oldYear, oldMonth)
	if err := t.cacheRepo.InvalidateCache(ctx, oldPeriodKey); err != nil {
		log.Warn("failed to delete cache from redis ",
			zap.Error(err),
			zap.String("cache_key", oldPeriodKey),
		)
	}

	// ทุบแคชของเดือนใหม่และปีใหม่ (กรณีผู้ใช้กดเปลี่ยนวันที่ข้ามเดือนย้อนหลัง)
	newPeriodKey := fmt.Sprintf("summary:monthly:%d-%02d", tx.TransactionDate.Year(), tx.TransactionDate.Month())
	if err := t.cacheRepo.InvalidateCache(ctx, newPeriodKey); err != nil {
		log.Warn("failed to delete cache from redis ",
			zap.Error(err),
			zap.String("cache_key", newPeriodKey),
		)
	}

	// ทุบแคชรายปีเพื่อความปลอดภัย
	yearPeriodKey := fmt.Sprintf("summary:yearly:%d", tx.TransactionDate.Year())
	if err := t.cacheRepo.InvalidateCache(ctx, yearPeriodKey); err != nil {
		log.Warn("failed to delete cache from redis ",
			zap.Error(err),
			zap.String("cache_key", yearPeriodKey),
		)
	}

	//  กรณีคนย้ายข้ามปี ก็ต้องทุบแคชของปีเก่าทิ้งด้วยเช่นกัน
	oldYearPeriodKey := fmt.Sprintf("summary:yearly:%d", oldYear)
	if err := t.cacheRepo.InvalidateCache(ctx, oldYearPeriodKey); err != nil {
		log.Warn("failed to delete cache from redis ",
			zap.Error(err),
			zap.String("cache_key", oldYearPeriodKey),
		)
	}

	return tx, nil

}

// FetchByTimeRange implements [domain.TransactionUsecase].
func (t *transactionUsecase) FetchTransactions(ctx context.Context, input domain.FetchTransactionInput) (*domain.FetchTransactionResult, error) {
	// Business Safeguard: ตั้งค่า Default Limit ป้องกันการดึงข้อมูลท่วมระบบ
	if input.Limit <= 0 {
		input.Limit = 20 // ดึงทีละ 20 รายการเป็นค่าเริ่มต้น
	}
	if input.Page < 0 {
		input.Page = 1
	}

	// ถ้าไม่ส่งเดือน/ปีมา ให้ใช้ของเดือนปัจจุบัน
	if input.Year == 0 {
		input.Year = timeutil.NowInBangkok().Year()
	}
	if input.Month == 0 {
		input.Month = int(timeutil.NowInBangkok().Month())
	}

	// กำหนดวันเริ่มต้นของเดือน
	startDate := time.Date(input.Year, time.Month(input.Month), 1, 0, 0, 0, 0, timeutil.BangKokLoc)

	// กำหนดวันสุดท้ายของเดือน (บวกไป 1 เดือนแล้วหักออก 1 นาโนวินาที)
	endDate := startDate.AddDate(0, 1, 0).Add(-time.Nanosecond)

	// คำนวณ Offset สำหรับ Pagination (สูตรมาตรฐานสากล)
	offset := (input.Page - 1) * input.Limit

	// ส่งข่อมูลช่วงเวลาไปให้ Repository
	txs, err := t.txRepo.FetchByTimeRange(ctx, domain.QueryTransactionParam{
		StartDate: startDate,
		EndDate:   endDate,
		Limit:     input.Limit,
		Offset:    offset,
	})
	if err != nil {
		return nil, err
	}

	totalItems, err := t.txRepo.CountByTimeRange(ctx, startDate, endDate)
	if err != nil {
		return nil, err
	}

	return &domain.FetchTransactionResult{
		Transactions: txs,
		TotalItems:   totalItems,
	}, nil
}

// GetDashboardSummary implements [domain.TransactionUsecase].
func (t *transactionUsecase) GetDashboardSummary(ctx context.Context, scope string, month int, year int) (*domain.DashboardSummary, error) {
	log := logger.Ctx(ctx)
	if log == nil {
		// ให้หันไปใช้ Logger ตัวที่สืบทอดมาจาก Constructor แทน ป้องกันแอปพัง (Panic)
		log = t.log
	}
	var periodKey string
	var rangeStart, rangeEnd time.Time

	if scope == "yearly" {
		// เรื่มวันที่ 1 jan - 31 Dec
		rangeStart, rangeEnd = timeutil.YearRangeBangkok(year)
		periodKey = fmt.Sprintf("summary:yearly:%d", year) // ผลลัพธ์ เช่น summary:yearly:2026
	} else {
		// เริ่มวันที่ 1 ของทุกเดือน
		scope = "monthly"
		// month มาจาก handler ซึ่ง validate ช่วง 1-12 แล้วก่อนถึงจุดนี้
		rangeStart, rangeEnd = timeutil.MonthRangeBangkok(year, month)
		periodKey = fmt.Sprintf("summary:monthly:%d-%02d", year, month) // ผลลัพธ์ เช่น summary:monthly:2026-06
	}

	// CalculateSummary ยังใช้ BETWEEN แบบ inclusive ทั้งสองด้าน จึงต้องแปลงขอบเขต
	// half-open [rangeStart, rangeEnd) ของ helper ให้เป็นขอบเขต inclusive ด้วยการ
	// ลบ 1 nanosecond จาก rangeEnd ก่อนส่งเข้า repository
	startDate := rangeStart
	endDate := rangeEnd.Add(-time.Nanosecond)

	// หาข้อมูล cashe เก่าจาก Redis
	cashedData, err := t.cacheRepo.GetCache(ctx, periodKey)
	if err == nil && cashedData != "" {
		log.Debug("redis cache hit", zap.String("cache_key", periodKey))

		var summary domain.DashboardSummary
		// แปลงข้อความ JSON string จาก Redis กลับมาเป็น Object ่โครงสร้างที่เราต้องการ
		if err := json.Unmarshal([]byte(cashedData), &summary); err == nil {
			return &summary, nil
		}
	}

	log.Debug("redis cache miss, fetching from database",
		zap.String("cache_key", periodKey),
	)

	// หาข้อมูลบน Database
	summary, err := t.txRepo.CalculateSummary(ctx, startDate, endDate, scope)
	if err != nil {
		return nil, err
	}

	// แปลงข้อมูลที่ได้มาให้เป็น JSon String เพื่อไปเขียนลงใน Redis
	jsonData, err := json.Marshal(summary)
	if err != nil {
		log.Error("failed to marshal dashboard summary for cache",
			zap.Error(err),
			zap.String("cache_key", periodKey),
		)
	} else {
		// ถ้าแปลงเป็น JSON string ได้ เราจะนำไปเขียนใน Redis
		if cacheErr := t.cacheRepo.SetCache(ctx, periodKey, string(jsonData)); cacheErr != nil {
			log.Warn("failed to write dashboard summary to redis cache",
				zap.Error(cacheErr),
				zap.String("cache_key", periodKey),
			)
		} else {
			log.Debug("successfully wrote dashboard summary to redis cache",
				zap.String("cache_key", periodKey),
			)
		}
	}

	return summary, nil
}

// invalidateSummaryCache ทุบแคช dashboard summary ของเดือนและปีที่ระบุ
func (t *transactionUsecase) invalidateSummaryCache(ctx context.Context, log logger.Logger, txDate time.Time) {
	periodKey := fmt.Sprintf("summary:monthly:%d-%02d", txDate.Year(), txDate.Month())
	if err := t.cacheRepo.InvalidateCache(ctx, periodKey); err != nil {
		log.Warn("failed to delete cache from redis ",
			zap.Error(err),
			zap.String("cache_key", periodKey),
		)
	}

	yearPeriodKey := fmt.Sprintf("summary:yearly:%d", txDate.Year())
	if err := t.cacheRepo.InvalidateCache(ctx, yearPeriodKey); err != nil {
		log.Warn("failed to delete cache from redis ",
			zap.Error(err),
			zap.String("cache_key", yearPeriodKey),
		)
	}
}

// CreateTransaction implements [domain.TransactionUsecase].
func (t *transactionUsecase) CreateTransaction(ctx context.Context, input domain.CreateTransactionParam) (*domain.Transaction, error) {
	log := logger.Ctx(ctx)
	if log == nil {
		log = t.log
	}

	// ตรวจสอบว่า account มีอยู่จริงและ active อยู่ (Decision #6, #17)
	account, err := t.accountRepo.GetByID(ctx, uint(input.AccountID))
	if err != nil {
		return nil, err
	}
	if !account.IsActive {
		return nil, domain.ErrAccountInactive
	}

	// category_id ต้องมี Category.Type ตรงกับ transaction_type ของธุรกรรมเอง (Ticket 03)
	if input.CategoryID != nil {
		if err := t.validateCategoryType(ctx, *input.CategoryID, input.TransactionType); err != nil {
			return nil, err
		}
	}

	txDate := timeutil.NowInBangkok()
	if input.TransactionDate != nil {
		txDate = *input.TransactionDate
	}

	accountID := input.AccountID
	newTx := &domain.Transaction{
		Amount:          input.Amount,
		TransactionType: input.TransactionType,
		Note:            input.Note,
		CategoryID:      input.CategoryID,
		AccountID:       &accountID,
		Source:          domain.TransactionSourceManual,
		TransactionDate: txDate,
	}

	if err := t.txRepo.Insert(ctx, newTx); err != nil {
		return nil, fmt.Errorf("failed to save trasaction to database: %w", err)
	}

	t.invalidateSummaryCache(ctx, log, newTx.TransactionDate)

	return newTx, nil
}

// CreateTransfer implements [domain.TransactionUsecase].
func (t *transactionUsecase) CreateTransfer(ctx context.Context, input domain.CreateTransferParam) (*domain.Transaction, error) {
	log := logger.Ctx(ctx)
	if log == nil {
		log = t.log
	}

	// category_id ต้องไม่ถูกส่งมาตอนสร้าง transfer (Decision #21)
	if input.CategoryID != nil {
		return nil, domain.ErrCategoryNotAllowedForTransfer
	}

	// from_account_id ต้องไม่เท่ากับ to_account_id (Decision #4)
	if input.FromAccountID == input.ToAccountID {
		return nil, domain.ErrTransferSameAccount
	}

	// ตรวจสอบว่าทั้งสองบัญชีมีอยู่จริงและ active อยู่ (Decision #22)
	fromAccount, err := t.accountRepo.GetByID(ctx, uint(input.FromAccountID))
	if err != nil {
		return nil, err
	}
	if !fromAccount.IsActive {
		return nil, domain.ErrAccountInactive
	}

	toAccount, err := t.accountRepo.GetByID(ctx, uint(input.ToAccountID))
	if err != nil {
		return nil, err
	}
	if !toAccount.IsActive {
		return nil, domain.ErrAccountInactive
	}

	txDate := timeutil.NowInBangkok()
	if input.TransactionDate != nil {
		txDate = *input.TransactionDate
	}

	fromAccountID := input.FromAccountID
	toAccountID := input.ToAccountID
	newTx := &domain.Transaction{
		Amount:          input.Amount,
		TransactionType: domain.TransactionTypeTransfer,
		Note:            input.Note,
		AccountID:       nil, // บังคับ nil เสมอสำหรับ transfer (Decision #20)
		FromAccountID:   &fromAccountID,
		ToAccountID:     &toAccountID,
		CategoryID:      nil,
		Source:          domain.TransactionSourceManual,
		TransactionDate: txDate,
	}

	if err := t.txRepo.Insert(ctx, newTx); err != nil {
		return nil, fmt.Errorf("failed to save trasaction to database: %w", err)
	}

	t.invalidateSummaryCache(ctx, log, newTx.TransactionDate)

	return newTx, nil
}

// SyncTransaction implements [domain.TransactionUsecase].
func (t *transactionUsecase) SyncTransaction(ctx context.Context, imageBytes []byte, localImageName string) (*domain.Transaction, error) {
	log := logger.Ctx(ctx)
	if log == nil {
		// ให้หันไปใช้ Logger ตัวที่สืบทอดมาจาก Constructor แทน ป้องกันแอปพัง (Panic)
		log = t.log
	}

	// 1. ตรวจชื่อไฟล์สลิปบน Redis cache ก่อน (fast-path)
	isImgProcessed, err := t.cacheRepo.CheckFileExists(ctx, localImageName)
	if err != nil {
		log.Warn("failed to check file existence in redis cache, falling back to database",
			zap.Error(err),
			zap.String("local_image_name", localImageName),
		)
	} else if isImgProcessed {
		log.Debug("sync transaction early short-circuit (file already processed in redis)",
			zap.String("local_image_name", localImageName),
		)
		return nil, nil
	}

	// 2. DB fallback check: ป้องกันสลิปซ้ำเมื่อ Redis miss/ล่ม และ fail-fast เมื่อ DB ล่มก่อนเรียก Gemini
	existsInDB, err := t.txRepo.ExistsByLocalImageName(ctx, localImageName)
	if err != nil {
		return nil, err
	}
	if existsInDB {
		log.Debug("sync transaction early short-circuit (file already exists in database)",
			zap.String("local_image_name", localImageName),
		)
		if cacheErr := t.cacheRepo.SetFileCache(ctx, localImageName); cacheErr != nil {
			log.Warn("failed to backfill file cache in redis",
				zap.Error(cacheErr),
				zap.String("local_image_name", localImageName),
			)
		}
		return nil, nil
	}

	// 3. โหลด active accounts ก่อนเรียก Gemini เพื่อ fail-fast เมื่อ DB มีปัญหาและไม่เสียโควตา AI
	activeAccounts, err := t.accountRepo.GetAllActive(ctx)
	if err != nil {
		return nil, err
	}

	// 4. ขอ Redis In-Flight Lock (SETNX) ป้องกัน concurrent retry จาก client ชนกันระหว่างรอ Gemini
	locked, lockErr := t.cacheRepo.AcquireFileLock(ctx, localImageName, slipInFlightLockTTL)
	if lockErr != nil {
		log.Warn("failed to acquire in-flight lock in redis, continuing with db unique index safety net",
			zap.Error(lockErr),
			zap.String("local_image_name", localImageName),
		)
	} else if !locked {
		log.Warn("sync transaction rejected because slip is already being processed in-flight",
			zap.String("local_image_name", localImageName),
		)
		return nil, domain.ErrSlipProcessingInFlight
	} else {
		defer func() {
			releaseCtx := ctx
			if ctx.Err() != nil {
				releaseCtx = context.WithoutCancel(ctx)
			}
			if releaseErr := t.cacheRepo.ReleaseFileLock(releaseCtx, localImageName); releaseErr != nil {
				log.Warn("failed to release in-flight lock in redis",
					zap.Error(releaseErr),
					zap.String("local_image_name", localImageName),
				)
			}
		}()
	}

	// 5. ส่งรูปให้ Gemini ประมวลผล
	slipResult, err := t.geminiRepo.ExtractData(ctx, imageBytes)
	if err != nil {
		return nil, err
	}

	// จัดการข้อมูลเบื้องต้น
	amount := slipResult.Amount
	if amount < 0 {
		log.Warn("gemini result contains negative amount, fallback to 0.00",
			zap.String("local_image_name", localImageName),
			zap.Float64("gemini_amount", amount),
		)
		amount = 0.00 // ถ้าอ่านค่าไม่ได้ หรือค่าติดลบกำหนดให้เป็นค่า 0 value
	}

	// จัดการเวลา
	parsedTime, err := timeutil.ParseAISlipTime(slipResult.TransTime)
	if err != nil {
		log.Warn("gemini result contains invalid trans_time, fallback to current time",
			zap.String("raw_trans_time", slipResult.TransTime),
			zap.Error(err),
		)
		parsedTime = timeutil.NowInBangkok()
	}

	// 6. Phase A0 Multi-Currency: แปลงสกุลเงินต่างประเทศ (เช่น USD จาก Dime!) เป็น THB + เติม Note
	currency := normalizeCurrency(slipResult.Currency)
	note := strings.TrimSpace(slipResult.SummaryNote)
	if currency != baseCurrency && amount > 0 {
		rate := slipResult.ExchangeRate
		if rate <= 0 && t.fxProvider != nil {
			fetchedRate, fxErr := t.fxProvider.GetRate(ctx, currency, baseCurrency, parsedTime)
			if fxErr != nil {
				return nil, fmt.Errorf("failed to resolve exchange rate %s->%s: %w", currency, baseCurrency, fxErr)
			}
			rate = fetchedRate
		}
		amount, note = convertToTHBAndBuildNote(amount, currency, rate, slipResult.SummaryNote)
	}

	// BR-1: จำแนกประเภทธุรกรรมจากชื่อผู้ส่ง/ผู้รับเทียบกับ OWNER_NAME_ALIASES
	txType := classifyTransactionType(slipResult.SenderName, slipResult.ReceiverName, t.ownerNameAliases)

	// BR-2: จับคู่บัญชีจาก app_name/destination_app_name พร้อม default routing สำหรับ Transfer และ Income
	accountID, fromAccountID, toAccountID := resolveSlipAccounts(
		txType,
		slipResult.AppName,
		slipResult.DestinationAppName,
		activeAccounts,
	)

	// บันทึก Transaction ใหม่ลงในฐานข้อมูล
	// CategoryID ปล่อย nil เสมอสำหรับ auto-scan (Gemini ไม่มีทางรู้ category จริง) — user PATCH เอาเอง
	newTx := &domain.Transaction{
		Amount:          amount,
		TransactionType: txType,
		SenderName:      slipResult.SenderName,
		ReceiverName:    slipResult.ReceiverName,
		Note:            note,
		AccountID:       accountID,
		FromAccountID:   fromAccountID,
		ToAccountID:     toAccountID,
		LocalImageName:  localImageName,
		TransactionDate: parsedTime,
		Source:          domain.TransactionSourceSlip,
		CategoryID:      nil,
	}

	if err := t.txRepo.Insert(ctx, newTx); err != nil {
		return nil, fmt.Errorf("failed to save trasaction to database: %w", err)
	}

	// เพิ่มข้อมูลในระบบ Cache หลังบันทึกข้อมูลเสร็จ
	if cacheErr := t.cacheRepo.SetFileCache(ctx, localImageName); cacheErr != nil {
		log.Warn("failed to set success file cache in redis",
			zap.Error(cacheErr),
			zap.String("local_image_name", localImageName),
		)
	}

	// ล้างแคชแดชบอร์ดสรุปผลทั้งรายเดือนและรายปี เพื่อคำนวณยอดใหม่
	t.invalidateSummaryCache(ctx, log, newTx.TransactionDate)

	return newTx, nil
}

// ParseVoiceExpense แปลงข้อความคำพูดเป็น Draft รายจ่ายโดยให้ Gemini แยกยอดเงิน โน้ต และจับคู่หมวดหมู่รายจ่ายจริงจาก DB (ยังไม่บันทึกลง DB)
func (t *transactionUsecase) ParseVoiceExpense(ctx context.Context, transcript string) (*domain.VoiceExpenseDraft, error) {
	trimmed := strings.TrimSpace(transcript)
	if trimmed == "" {
		return nil, domain.ErrInvalidInput
	}

	categories, err := t.categoryRepo.GetByType(ctx, domain.TransactionTypeExpense)
	if err != nil {
		return nil, err
	}

	parsed, err := t.geminiRepo.ParseVoiceExpense(ctx, trimmed, categories)
	if err != nil {
		return nil, err
	}

	if parsed == nil || math.IsNaN(parsed.Amount) || math.IsInf(parsed.Amount, 0) || parsed.Amount <= 0 {
		return nil, domain.ErrVoiceParseFailed
	}

	var matchedCategory *domain.Category
	if parsed.CategoryID > 0 {
		for i := range categories {
			if categories[i].ID == parsed.CategoryID {
				catCopy := categories[i]
				matchedCategory = &catCopy
				break
			}
		}
	}

	note := strings.TrimSpace(parsed.Note)
	if runes := []rune(note); len(runes) > 255 {
		note = string(runes[:255])
	}

	return &domain.VoiceExpenseDraft{
		Amount:        math.Round(parsed.Amount*100) / 100,
		Note:          note,
		Category:      matchedCategory,
		RawTranscript: trimmed,
	}, nil
}

func NewTransactionUsecase(txRepo domain.TransactionRepository,
	cacheRepo domain.CacheRepository,
	geminiRepo domain.GeminiSlipRepository,
	accountRepo domain.AccountRepo,
	categoryRepo domain.CategoryRepo,
	fxProvider domain.ExchangeRateProvider,
	ownerNameAliases []string,
	log logger.Logger) domain.TransactionUsecase {
	return &transactionUsecase{
		txRepo:           txRepo,
		cacheRepo:        cacheRepo,
		geminiRepo:       geminiRepo,
		accountRepo:      accountRepo,
		categoryRepo:     categoryRepo,
		fxProvider:       fxProvider,
		ownerNameAliases: ownerNameAliases,
		log:              log,
	}
}
