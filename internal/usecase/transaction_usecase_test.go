package usecase_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/Jaruvat303/cashlog/internal/domain"
	"github.com/Jaruvat303/cashlog/internal/usecase"
	"github.com/Jaruvat303/cashlog/pkg"
	"github.com/Jaruvat303/cashlog/pkg/logger"
	"github.com/Jaruvat303/cashlog/pkg/timeutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestFetchTransactions(t *testing.T) {
	transactionType := "expense"
	// กำหนดวันเริ่มต้นของเดือน
	startDate := time.Date(2026, time.Month(6), 1, 0, 0, 0, 0, timeutil.BangKokLoc)

	// กำหนดวันสุดท้ายของเดือน (บวกไป 1 เดือนแล้วหักออก 1 นาโนวินาที)
	endDate := startDate.AddDate(0, 1, 0).Add(-time.Nanosecond)

	mockInput := domain.FetchTransactionInput{
		Year:  2026,
		Month: 6,
		Page:  1,
		Limit: 20,
	}

	mockQueryParam := domain.QueryTransactionParam{
		StartDate: startDate,
		EndDate:   endDate,
		Limit:     20,
		Offset:    0,
	}

	mockMonthlyHistory := []domain.Transaction{
		{
			ID:              1,
			Amount:          2600,
			TransactionType: transactionType,
			LocalImageName:  "image1.jpg",
		},
		{
			ID:              2,
			Amount:          2000,
			TransactionType: transactionType,
			LocalImageName:  "image.jpg",
		},
	}

	mockFetchTransactionResult := &domain.FetchTransactionResult{
		Transactions: mockMonthlyHistory,
		TotalItems:   int64(len(mockMonthlyHistory)),
	}

	tests := []struct {
		name           string
		input          domain.FetchTransactionInput
		setupMock      func(repo *domain.TransactionRepositoryMock, cache *domain.TransactionCacheRepositoryMock)
		expectedResult *domain.FetchTransactionResult
		expectedError  bool
	}{
		{
			name:  "1. Successfully",
			input: mockInput,
			setupMock: func(repo *domain.TransactionRepositoryMock, cache *domain.TransactionCacheRepositoryMock) {
				ctx := mock.Anything

				repo.On("FetchByTimeRange", ctx, mockQueryParam).Return(mockMonthlyHistory, nil)
				repo.On("CountByTimeRange", ctx, startDate, endDate).Return(int64(len(mockMonthlyHistory)), nil)
			},
			expectedResult: mockFetchTransactionResult,
			expectedError:  false,
		},
		{
			name:  "2. DB Error",
			input: mockInput,
			setupMock: func(repo *domain.TransactionRepositoryMock, cache *domain.TransactionCacheRepositoryMock) {
				ctx := mock.Anything
				repo.On("FetchByTimeRange", ctx, mockQueryParam).Return(nil, errors.New("DB Error"))
			},
			expectedResult: nil,
			expectedError:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			mockRepo := new(domain.TransactionRepositoryMock)
			mockCacheRepo := new(domain.TransactionCacheRepositoryMock)
			mockGemini := new(domain.GeminiSlipRepositoryMock)
			mockLogger := logger.NewNopLogger()
			ctx := context.Background()

			tt.setupMock(mockRepo, mockCacheRepo)

			txUsecase := usecase.NewTransactionUsecase(mockRepo, mockCacheRepo, mockGemini, nil, nil, nil, nil, mockLogger)

			// Act
			result, err := txUsecase.FetchTransactions(ctx, tt.input)

			// Assert
			if tt.expectedError {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.Equal(t, tt.expectedResult, result)
			}

			mockRepo.AssertExpectations(t)
			mockCacheRepo.AssertExpectations(t)
		})
	}
}

func TestGetDashboardSummary(t *testing.T) {
	// จำลองข่อมูลที่จะส่งกลับมาจาก Cache หรือ DB
	mockSummary := &domain.DashboardSummary{
		TotalIncome:  15000.0,
		TotalExpense: 5000.0,
		Scope:        "monthly",
		Month:        6,
		Year:         2026,
	}
	mockSummaryJSON, _ := json.Marshal(mockSummary)

	// โตรงสร้าง Table-Driven Test
	tests := []struct {
		name           string
		scope          string
		month          int
		year           int
		setupMock      func(repo *domain.TransactionRepositoryMock, cache *domain.TransactionCacheRepositoryMock)
		expectedResult *domain.DashboardSummary
		expectedError  bool
	}{
		{
			name:  "1. Cache Hit - Monthly",
			scope: "monthly",
			month: 6,
			year:  2026,
			setupMock: func(repo *domain.TransactionRepositoryMock, cache *domain.TransactionCacheRepositoryMock) {
				ctx := mock.Anything
				periodKey := "summary:monthly:2026-06"

				// จำลองว่า Redis มีข้อมูล (GetCache คืน string JSON,error เป็น nil)
				cache.On("GetCache", ctx, periodKey).Return(string(mockSummaryJSON), nil)

				// พอ Cache Hit แล้ว โค้ดจะไม่วิ่งไปหา Database แน่นอน (ไม่ต้องตั้งค่า repo)
			},
			expectedResult: mockSummary,
			expectedError:  false,
		},
		{
			name:  "2. Cache Miss & Fetch DB Success (Monthly) - ไม่เจอใน Cache แต่ดึงจาก DB ได้ และ Save Cache สำเร็จ",
			scope: "monthly",
			month: 6,
			year:  2026,
			setupMock: func(repo *domain.TransactionRepositoryMock, cache *domain.TransactionCacheRepositoryMock) {
				ctx := mock.Anything
				startDate := time.Date(2026, time.Month(6), 1, 0, 0, 0, 0, timeutil.BangKokLoc)
				endDate := startDate.AddDate(0, 1, 0).Add(-time.Nanosecond)
				periodKey := "summary:monthly:2026-06"

				// จำลองการดึง Cache แล้วไม่เจอ
				cache.On("GetCache", ctx, periodKey).Return("", errors.New("cache miss"))

				// จำลองว่าตำนวนจาก DB สำเร็จ
				repo.On("CalculateSummary", ctx, startDate, endDate, "monthly").Return(mockSummary, nil)

				// บันทึก Cache หลังจากดึง DB เสร็จ
				cache.On("SetCache", ctx, periodKey, mock.Anything).Return(nil)
			},
			expectedResult: mockSummary,
			expectedError:  false,
		},
		{
			name:  "3. Cache Miss & Fatch DB Success - Yearly",
			scope: "yearly",
			month: 1,
			year:  2026,
			setupMock: func(repo *domain.TransactionRepositoryMock, cache *domain.TransactionCacheRepositoryMock) {
				ctx := mock.Anything
				periodKey := "summary:yearly:2026"

				// กำหนดวันเริ่มต้นและวันสุดท้าย
				startDate := time.Date(2026, time.January, 1, 0, 0, 0, 0, timeutil.BangKokLoc)
				endDate := startDate.AddDate(1, 0, 0).Add(-time.Nanosecond)

				yearlySummary := &domain.DashboardSummary{
					TotalIncome:  150000.0,
					TotalExpense: 40000.0,
					Scope:        "yearly",
					Year:         2026,
				}

				cache.On("GetCache", ctx, periodKey).Return("", errors.New("cache miss"))
				repo.On("CalculateSummary", ctx, startDate, endDate, "yearly").Return(yearlySummary, nil)
				cache.On("SetCache", ctx, periodKey, mock.Anything).Return(nil)
			},
			expectedResult: &domain.DashboardSummary{
				TotalIncome:  150000.0,
				TotalExpense: 40000.0,
				Scope:        "yearly",
				Year:         2026,
			},
			expectedError: false,
		},
		{
			name:  "4. Database Failure - ค้นหาจาก DB พัง",
			scope: "monthly",
			month: 6,
			year:  2026,
			setupMock: func(repo *domain.TransactionRepositoryMock, cache *domain.TransactionCacheRepositoryMock) {
				ctx := mock.Anything
				periodKey := "summary:monthly:2026-06"

				startDate := time.Date(2026, time.Month(6), 1, 0, 0, 0, 0, timeutil.BangKokLoc)
				endDate := startDate.AddDate(0, 1, 0).Add(-time.Nanosecond)

				cache.On("GetCache", ctx, periodKey).Return("", errors.New("cache miss"))

				// จำลองการพังของ DB
				repo.On("CalculateSummary", ctx, startDate, endDate, "monthly").Return(nil, errors.New("database connection timeout"))
			},
			expectedResult: nil,
			expectedError:  true,
		},
	}

	// for loop test
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange: สร้างวัตถุจำลองและฉีดเข้าไปใน usecase
			mockRepo := new(domain.TransactionRepositoryMock)
			mockCache := new(domain.TransactionCacheRepositoryMock)
			mockGemini := new(domain.GeminiSlipRepositoryMock)
			mockLogger := logger.NewNopLogger()
			ctx := context.Background()

			tt.setupMock(mockRepo, mockCache)

			logger.InitLogger("development")
			// นำ Mock ไปใส่ใน usecase
			txUsecase := usecase.NewTransactionUsecase(mockRepo, mockCache, mockGemini, nil, nil, nil, nil, mockLogger)

			// Act
			result, err := txUsecase.GetDashboardSummary(ctx, tt.scope, tt.month, tt.year)

			// Assert
			if tt.expectedError {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.Equal(t, tt.expectedResult.Scope, result.Scope)
				assert.Equal(t, tt.expectedResult.TotalIncome, result.TotalIncome)
				assert.Equal(t, tt.expectedResult.TotalExpense, result.TotalExpense)
			}

			mockRepo.AssertExpectations(t)
			mockCache.AssertExpectations(t)

		})
	}
}

func TestDeleteTransaction(t *testing.T) {
	mockFetchTransaction := &domain.Transaction{
		ID:         1,
		Amount:     200,
		Note:       "",
		CategoryID: pkg.PTR(int64(1)),
	}

	tests := []struct {
		name          string
		id            uint
		setupMock     func(repo *domain.TransactionRepositoryMock, cache *domain.TransactionCacheRepositoryMock)
		expectedError bool
	}{
		{
			name: "1. DB Error - ค้นหาข้อมูล Transaction ไม่พบ",
			id:   99,
			setupMock: func(repo *domain.TransactionRepositoryMock, cache *domain.TransactionCacheRepositoryMock) {
				repo.On("GetByID", mock.Anything, uint(99)).Return(nil, domain.ErrNotFound)
			},

			expectedError: true,
		},
		{
			name: "2. DB Error - ลบข้อมูลไม่สำเร็จ ฐานข้อมูลมีปัญหา",
			id:   1,
			setupMock: func(repo *domain.TransactionRepositoryMock, cache *domain.TransactionCacheRepositoryMock) {
				repo.On("GetByID", mock.Anything, uint(1)).Return(mockFetchTransaction, nil)
				repo.On("Delete", mock.Anything, uint(1)).Return(domain.ErrInternalDB)
			},
			expectedError: true,
		},
		{
			name: "3. Success - ลบข้อมูลสำเร็จ",
			id:   1,
			setupMock: func(repo *domain.TransactionRepositoryMock, cache *domain.TransactionCacheRepositoryMock) {
				repo.On("GetByID", mock.Anything, uint(1)).Return(mockFetchTransaction, nil)
				repo.On("Delete", mock.Anything, uint(1)).Return(nil)
				cache.On("InvalidateCache", mock.Anything, mock.Anything).Return(nil)
			},
			expectedError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			mockRepo := new(domain.TransactionRepositoryMock)
			mockCache := new(domain.TransactionCacheRepositoryMock)
			mockGemini := new(domain.GeminiSlipRepositoryMock)
			mockLogger := logger.NewNopLogger()

			tt.setupMock(mockRepo, mockCache)

			ctx := context.Background()

			uc := usecase.NewTransactionUsecase(mockRepo, mockCache, mockGemini, nil, nil, nil, nil, mockLogger)

			// Act
			err := uc.DeleteTransaction(ctx, tt.id)

			// Assert
			if tt.expectedError {
				assert.Error(t, err)
			} else {
				assert.Nil(t, err)
			}

			mockRepo.AssertExpectations(t)
			mockCache.AssertExpectations(t)

		})
	}

}

func TestCreateTransaction(t *testing.T) {
	mockActiveAccount := &domain.Account{
		ID:       1,
		Name:     "เงินสด",
		IsActive: true,
	}

	tests := []struct {
		name          string
		input         domain.CreateTransactionParam
		setupMock     func(repo *domain.TransactionRepositoryMock, cache *domain.TransactionCacheRepositoryMock, account *domain.AccountRepositoryMock, category *domain.CategoryRepositoryMock)
		expectedError bool
		expectedErrIs error
	}{
		{
			name: "1. Success - category_id ตรงกับ transaction_type",
			input: domain.CreateTransactionParam{
				Amount:          100,
				TransactionType: domain.TransactionTypeExpense,
				AccountID:       1,
				CategoryID:      pkg.PTR(int64(3)),
			},
			setupMock: func(repo *domain.TransactionRepositoryMock, cache *domain.TransactionCacheRepositoryMock, account *domain.AccountRepositoryMock, category *domain.CategoryRepositoryMock) {
				account.On("GetByID", mock.Anything, uint(1)).Return(mockActiveAccount, nil)
				category.On("GetByID", mock.Anything, uint(3)).Return(&domain.Category{ID: 3, Type: domain.TransactionTypeExpense}, nil)
				repo.On("Insert", mock.Anything, mock.MatchedBy(func(tx *domain.Transaction) bool {
					return tx.CategoryID != nil && *tx.CategoryID == 3
				})).Return(nil)
				cache.On("InvalidateCache", mock.Anything, mock.Anything).Return(nil)
			},
			expectedError: false,
		},
		{
			name: "2. Rejected - category_id เป็นประเภท income แต่ transaction เป็น expense",
			input: domain.CreateTransactionParam{
				Amount:          100,
				TransactionType: domain.TransactionTypeExpense,
				AccountID:       1,
				CategoryID:      pkg.PTR(int64(5)),
			},
			setupMock: func(repo *domain.TransactionRepositoryMock, cache *domain.TransactionCacheRepositoryMock, account *domain.AccountRepositoryMock, category *domain.CategoryRepositoryMock) {
				account.On("GetByID", mock.Anything, uint(1)).Return(mockActiveAccount, nil)
				category.On("GetByID", mock.Anything, uint(5)).Return(&domain.Category{ID: 5, Type: domain.TransactionTypeIncome}, nil)
				// repo.Insert ต้องไม่ถูกเรียก เพราะ validation ต้อง reject ก่อนบันทึก
			},
			expectedError: true,
			expectedErrIs: domain.ErrCategoryTypeMismatch,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			mockRepo := new(domain.TransactionRepositoryMock)
			mockCache := new(domain.TransactionCacheRepositoryMock)
			mockGemini := new(domain.GeminiSlipRepositoryMock)
			mockAccount := new(domain.AccountRepositoryMock)
			mockCategory := new(domain.CategoryRepositoryMock)
			mockLogger := logger.NewNopLogger()

			ctx := context.Background()

			tt.setupMock(mockRepo, mockCache, mockAccount, mockCategory)

			uc := usecase.NewTransactionUsecase(mockRepo, mockCache, mockGemini, mockAccount, mockCategory, nil, nil, mockLogger)

			// Act
			result, err := uc.CreateTransaction(ctx, tt.input)

			// Assert
			if tt.expectedError {
				assert.Nil(t, result)
				assert.Error(t, err)
				if tt.expectedErrIs != nil {
					assert.ErrorIs(t, err, tt.expectedErrIs)
				}
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
			}

			mockRepo.AssertExpectations(t)
			mockCache.AssertExpectations(t)
			mockAccount.AssertExpectations(t)
			mockCategory.AssertExpectations(t)
		})
	}
}

func TestUpdateTransaction(t *testing.T) {
	// 1. กำหนดเวลาคงที่ (Fixed Time) ไว้ที่ด้านบนสุด
	fixedTime := time.Date(2026, time.June, 19, 16, 0, 0, 0, time.Local)
	mockInput := domain.UpdateTransactionParam{
		Amount:          pkg.PTR(200.0),
		Note:            pkg.PTR("edit amount"),
		CategoryID:      pkg.PTR(int64(3)),
		TransactionDate: pkg.PTR(fixedTime),
	}
	mockFetchTransaction := &domain.Transaction{
		ID:              1,
		Amount:          0,
		Note:            "",
		TransactionType: domain.TransactionTypeExpense,
		CategoryID:      pkg.PTR(int64(1)),
	}

	mockResult := &domain.Transaction{
		ID:              1,
		Amount:          200,
		TransactionType: domain.TransactionTypeExpense,
		CategoryID:      pkg.PTR(int64(3)),
		Note:            "edit amount",
		TransactionDate: fixedTime,
	}

	tests := []struct {
		name           string
		id             uint
		input          domain.UpdateTransactionParam
		setupMock      func(repo *domain.TransactionRepositoryMock, cache *domain.TransactionCacheRepositoryMock, category *domain.CategoryRepositoryMock)
		expectedResult *domain.Transaction
		expectedError  bool
		expectedErrIs  error
	}{
		{
			name:  "1. Database Failure - ไม่สามารถหาข้อมูล Transaction จาก ID ได้",
			id:    uint(99),
			input: mockInput,
			setupMock: func(repo *domain.TransactionRepositoryMock, cache *domain.TransactionCacheRepositoryMock, category *domain.CategoryRepositoryMock) {
				repo.On("GetByID", mock.Anything, uint(99)).Return(nil, domain.ErrNotFound)

			},
			expectedResult: nil,
			expectedError:  true,
		},
		{
			name:  "2. Sucess case - แก้ไขข้อมูลสำเร็จ",
			id:    uint(1),
			input: mockInput,
			setupMock: func(repo *domain.TransactionRepositoryMock, cache *domain.TransactionCacheRepositoryMock, category *domain.CategoryRepositoryMock) {
				repo.On("GetByID", mock.Anything, uint(1)).Return(mockFetchTransaction, nil)
				category.On("GetByID", mock.Anything, uint(3)).Return(&domain.Category{ID: 3, Type: domain.TransactionTypeExpense}, nil)
				repo.On("Update", mock.Anything, mock.MatchedBy(func(tx *domain.Transaction) bool {
					return tx.ID == 1 &&
						tx.Amount == 200 &&
						tx.Note == "edit amount" &&
						tx.CategoryID != nil && *tx.CategoryID == 3

				})).Return(nil)

				cache.On("InvalidateCache", mock.Anything, mock.Anything).Return(nil)
			},
			expectedResult: mockResult,
			expectedError:  false,
		},
		{
			name:  "3. Datebase Error - ฐานข้อมูลมีปัญหาไม่สามารถระบุได้",
			id:    uint(1),
			input: mockInput,
			setupMock: func(repo *domain.TransactionRepositoryMock, cache *domain.TransactionCacheRepositoryMock, category *domain.CategoryRepositoryMock) {
				repo.On("GetByID", mock.Anything, uint(1)).Return(mockFetchTransaction, nil)
				category.On("GetByID", mock.Anything, uint(3)).Return(&domain.Category{ID: 3, Type: domain.TransactionTypeExpense}, nil)
				repo.On("Update", mock.Anything, mockFetchTransaction).Return(domain.ErrInternalDB)

			},
			expectedResult: nil,
			expectedError:  true,
		},
		{
			name: "4. Category Type Mismatch - category_id เป็นประเภท income แต่ transaction เป็น expense",
			id:   uint(1),
			input: domain.UpdateTransactionParam{
				CategoryID: pkg.PTR(int64(5)),
			},
			setupMock: func(repo *domain.TransactionRepositoryMock, cache *domain.TransactionCacheRepositoryMock, category *domain.CategoryRepositoryMock) {
				repo.On("GetByID", mock.Anything, uint(1)).Return(mockFetchTransaction, nil)
				category.On("GetByID", mock.Anything, uint(5)).Return(&domain.Category{ID: 5, Type: domain.TransactionTypeIncome}, nil)
				// repo.Update ต้องไม่ถูกเรียก เพราะ validation ต้อง reject ก่อนบันทึก
			},
			expectedResult: nil,
			expectedError:  true,
			expectedErrIs:  domain.ErrCategoryTypeMismatch,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			mockRepo := new(domain.TransactionRepositoryMock)
			mockCache := new(domain.TransactionCacheRepositoryMock)
			mockGemini := new(domain.GeminiSlipRepositoryMock)
			mockCategory := new(domain.CategoryRepositoryMock)
			mockLogger := logger.NewNopLogger()

			ctx := context.Background()

			tt.setupMock(mockRepo, mockCache, mockCategory)

			uc := usecase.NewTransactionUsecase(mockRepo, mockCache, mockGemini, nil, mockCategory, nil, nil, mockLogger)

			// Act
			result, err := uc.UpdateTransaction(ctx, tt.id, tt.input)

			// Assert
			if tt.expectedError {
				assert.Nil(t, result)
				assert.NotNil(t, err)
				assert.Error(t, err)
				if tt.expectedErrIs != nil {
					assert.ErrorIs(t, err, tt.expectedErrIs)
				}
			} else {
				assert.Nil(t, err)
				assert.NotNil(t, result)
				assert.Equal(t, tt.expectedResult.ID, tt.id)
			}

			mockRepo.AssertExpectations(t)
			mockCache.AssertExpectations(t)
			mockCategory.AssertExpectations(t)

		})
	}
}

func TestUpdateTransaction_TransactionTypeConversion(t *testing.T) {
	activeAccount := func(id int64) *domain.Account {
		return &domain.Account{ID: id, Name: "บัญชีทดสอบ", IsActive: true}
	}

	tests := []struct {
		name          string
		id            uint
		input         domain.UpdateTransactionParam
		setupMock     func(repo *domain.TransactionRepositoryMock, cache *domain.TransactionCacheRepositoryMock, account *domain.AccountRepositoryMock, category *domain.CategoryRepositoryMock)
		expectedError bool
		expectedErrIs error
	}{
		{
			name: "1. income -> expense: ใช้ account_id เดิม, ต้องส่ง category_id ใหม่ให้ตรง type",
			id:   1,
			input: domain.UpdateTransactionParam{
				TransactionType: pkg.PTR(domain.TransactionTypeExpense),
				CategoryID:      pkg.PTR(int64(200)),
			},
			setupMock: func(repo *domain.TransactionRepositoryMock, cache *domain.TransactionCacheRepositoryMock, account *domain.AccountRepositoryMock, category *domain.CategoryRepositoryMock) {
				repo.On("GetByID", mock.Anything, uint(1)).Return(&domain.Transaction{
					ID:              1,
					TransactionType: domain.TransactionTypeIncome,
					AccountID:       pkg.PTR(int64(10)),
					CategoryID:      pkg.PTR(int64(100)),
				}, nil)
				category.On("GetByID", mock.Anything, uint(200)).Return(&domain.Category{ID: 200, Type: domain.TransactionTypeExpense}, nil)
				repo.On("Update", mock.Anything, mock.MatchedBy(func(tx *domain.Transaction) bool {
					return tx.TransactionType == domain.TransactionTypeExpense &&
						tx.AccountID != nil && *tx.AccountID == 10 &&
						tx.CategoryID != nil && *tx.CategoryID == 200 &&
						tx.FromAccountID == nil && tx.ToAccountID == nil
				})).Return(nil)
				cache.On("InvalidateCache", mock.Anything, mock.Anything).Return(nil)
			},
			expectedError: false,
		},
		{
			name: "2. income -> transfer: ต้องส่ง from_account_id/to_account_id มาพร้อมกัน, เคลียร์ account_id/category_id",
			id:   2,
			input: domain.UpdateTransactionParam{
				TransactionType: pkg.PTR(domain.TransactionTypeTransfer),
				FromAccountID:   pkg.PTR(int64(20)),
				ToAccountID:     pkg.PTR(int64(21)),
			},
			setupMock: func(repo *domain.TransactionRepositoryMock, cache *domain.TransactionCacheRepositoryMock, account *domain.AccountRepositoryMock, category *domain.CategoryRepositoryMock) {
				repo.On("GetByID", mock.Anything, uint(2)).Return(&domain.Transaction{
					ID:              2,
					TransactionType: domain.TransactionTypeIncome,
					AccountID:       pkg.PTR(int64(10)),
					CategoryID:      pkg.PTR(int64(100)),
				}, nil)
				account.On("GetByID", mock.Anything, uint(20)).Return(activeAccount(20), nil)
				account.On("GetByID", mock.Anything, uint(21)).Return(activeAccount(21), nil)
				repo.On("Update", mock.Anything, mock.MatchedBy(func(tx *domain.Transaction) bool {
					return tx.TransactionType == domain.TransactionTypeTransfer &&
						tx.AccountID == nil && tx.CategoryID == nil &&
						tx.FromAccountID != nil && *tx.FromAccountID == 20 &&
						tx.ToAccountID != nil && *tx.ToAccountID == 21
				})).Return(nil)
				cache.On("InvalidateCache", mock.Anything, mock.Anything).Return(nil)
			},
			expectedError: false,
		},
		{
			name: "3. expense -> income: account_id เดิม compatible, ไม่ต้องส่งใหม่",
			id:   3,
			input: domain.UpdateTransactionParam{
				TransactionType: pkg.PTR(domain.TransactionTypeIncome),
				CategoryID:      pkg.PTR(int64(100)),
			},
			setupMock: func(repo *domain.TransactionRepositoryMock, cache *domain.TransactionCacheRepositoryMock, account *domain.AccountRepositoryMock, category *domain.CategoryRepositoryMock) {
				repo.On("GetByID", mock.Anything, uint(3)).Return(&domain.Transaction{
					ID:              3,
					TransactionType: domain.TransactionTypeExpense,
					AccountID:       pkg.PTR(int64(11)),
					CategoryID:      pkg.PTR(int64(200)),
				}, nil)
				category.On("GetByID", mock.Anything, uint(100)).Return(&domain.Category{ID: 100, Type: domain.TransactionTypeIncome}, nil)
				repo.On("Update", mock.Anything, mock.MatchedBy(func(tx *domain.Transaction) bool {
					return tx.TransactionType == domain.TransactionTypeIncome &&
						tx.AccountID != nil && *tx.AccountID == 11 &&
						tx.CategoryID != nil && *tx.CategoryID == 100 &&
						tx.FromAccountID == nil && tx.ToAccountID == nil
				})).Return(nil)
				cache.On("InvalidateCache", mock.Anything, mock.Anything).Return(nil)
			},
			expectedError: false,
		},
		{
			name: "4. expense -> transfer: เคลียร์ account_id/category_id, ตั้ง from/to ใหม่",
			id:   4,
			input: domain.UpdateTransactionParam{
				TransactionType: pkg.PTR(domain.TransactionTypeTransfer),
				FromAccountID:   pkg.PTR(int64(22)),
				ToAccountID:     pkg.PTR(int64(23)),
			},
			setupMock: func(repo *domain.TransactionRepositoryMock, cache *domain.TransactionCacheRepositoryMock, account *domain.AccountRepositoryMock, category *domain.CategoryRepositoryMock) {
				repo.On("GetByID", mock.Anything, uint(4)).Return(&domain.Transaction{
					ID:              4,
					TransactionType: domain.TransactionTypeExpense,
					AccountID:       pkg.PTR(int64(12)),
					CategoryID:      pkg.PTR(int64(200)),
				}, nil)
				account.On("GetByID", mock.Anything, uint(22)).Return(activeAccount(22), nil)
				account.On("GetByID", mock.Anything, uint(23)).Return(activeAccount(23), nil)
				repo.On("Update", mock.Anything, mock.MatchedBy(func(tx *domain.Transaction) bool {
					return tx.TransactionType == domain.TransactionTypeTransfer &&
						tx.AccountID == nil && tx.CategoryID == nil &&
						tx.FromAccountID != nil && *tx.FromAccountID == 22 &&
						tx.ToAccountID != nil && *tx.ToAccountID == 23
				})).Return(nil)
				cache.On("InvalidateCache", mock.Anything, mock.Anything).Return(nil)
			},
			expectedError: false,
		},
		{
			name: "5. transfer -> income: ต้องส่ง account_id ใหม่มาด้วย เพราะ transfer ไม่เคยมี account_id",
			id:   5,
			input: domain.UpdateTransactionParam{
				TransactionType: pkg.PTR(domain.TransactionTypeIncome),
				AccountID:       pkg.PTR(int64(13)),
			},
			setupMock: func(repo *domain.TransactionRepositoryMock, cache *domain.TransactionCacheRepositoryMock, account *domain.AccountRepositoryMock, category *domain.CategoryRepositoryMock) {
				repo.On("GetByID", mock.Anything, uint(5)).Return(&domain.Transaction{
					ID:              5,
					TransactionType: domain.TransactionTypeTransfer,
					FromAccountID:   pkg.PTR(int64(30)),
					ToAccountID:     pkg.PTR(int64(31)),
				}, nil)
				account.On("GetByID", mock.Anything, uint(13)).Return(activeAccount(13), nil)
				repo.On("Update", mock.Anything, mock.MatchedBy(func(tx *domain.Transaction) bool {
					return tx.TransactionType == domain.TransactionTypeIncome &&
						tx.AccountID != nil && *tx.AccountID == 13 &&
						tx.CategoryID == nil &&
						tx.FromAccountID == nil && tx.ToAccountID == nil
				})).Return(nil)
				cache.On("InvalidateCache", mock.Anything, mock.Anything).Return(nil)
			},
			expectedError: false,
		},
		{
			name: "6. transfer -> expense: ต้องส่ง account_id ใหม่มาด้วย, category_id ใหม่ต้องตรง type",
			id:   6,
			input: domain.UpdateTransactionParam{
				TransactionType: pkg.PTR(domain.TransactionTypeExpense),
				AccountID:       pkg.PTR(int64(14)),
				CategoryID:      pkg.PTR(int64(200)),
			},
			setupMock: func(repo *domain.TransactionRepositoryMock, cache *domain.TransactionCacheRepositoryMock, account *domain.AccountRepositoryMock, category *domain.CategoryRepositoryMock) {
				repo.On("GetByID", mock.Anything, uint(6)).Return(&domain.Transaction{
					ID:              6,
					TransactionType: domain.TransactionTypeTransfer,
					FromAccountID:   pkg.PTR(int64(32)),
					ToAccountID:     pkg.PTR(int64(33)),
				}, nil)
				account.On("GetByID", mock.Anything, uint(14)).Return(activeAccount(14), nil)
				category.On("GetByID", mock.Anything, uint(200)).Return(&domain.Category{ID: 200, Type: domain.TransactionTypeExpense}, nil)
				repo.On("Update", mock.Anything, mock.MatchedBy(func(tx *domain.Transaction) bool {
					return tx.TransactionType == domain.TransactionTypeExpense &&
						tx.AccountID != nil && *tx.AccountID == 14 &&
						tx.CategoryID != nil && *tx.CategoryID == 200 &&
						tx.FromAccountID == nil && tx.ToAccountID == nil
				})).Return(nil)
				cache.On("InvalidateCache", mock.Anything, mock.Anything).Return(nil)
			},
			expectedError: false,
		},
		{
			name: "7. Rejected - แปลงเป็น transfer แต่ส่ง to_account_id มาไม่ครบ",
			id:   7,
			input: domain.UpdateTransactionParam{
				TransactionType: pkg.PTR(domain.TransactionTypeTransfer),
				FromAccountID:   pkg.PTR(int64(40)),
			},
			setupMock: func(repo *domain.TransactionRepositoryMock, cache *domain.TransactionCacheRepositoryMock, account *domain.AccountRepositoryMock, category *domain.CategoryRepositoryMock) {
				repo.On("GetByID", mock.Anything, uint(7)).Return(&domain.Transaction{
					ID:              7,
					TransactionType: domain.TransactionTypeExpense,
					AccountID:       pkg.PTR(int64(15)),
				}, nil)
				// ต้อง reject ก่อนแตะ account/category repo หรือ repo.Update ใดๆ ทั้งสิ้น
			},
			expectedError: true,
			expectedErrIs: domain.ErrTransferAccountsRequired,
		},
		{
			name: "8. Rejected - แปลงเป็น income แต่ไม่มี account_id ที่ใช้ได้ (มาจาก transfer, ไม่ส่งใหม่)",
			id:   8,
			input: domain.UpdateTransactionParam{
				TransactionType: pkg.PTR(domain.TransactionTypeIncome),
			},
			setupMock: func(repo *domain.TransactionRepositoryMock, cache *domain.TransactionCacheRepositoryMock, account *domain.AccountRepositoryMock, category *domain.CategoryRepositoryMock) {
				repo.On("GetByID", mock.Anything, uint(8)).Return(&domain.Transaction{
					ID:              8,
					TransactionType: domain.TransactionTypeTransfer,
					FromAccountID:   pkg.PTR(int64(41)),
					ToAccountID:     pkg.PTR(int64(42)),
				}, nil)
			},
			expectedError: true,
			expectedErrIs: domain.ErrAccountRequiredForConversion,
		},
		{
			name: "9. Rejected - category_id ที่ส่งมาพร้อมการแปลง type ไม่ตรงกับ type หลังแปลง",
			id:   9,
			input: domain.UpdateTransactionParam{
				TransactionType: pkg.PTR(domain.TransactionTypeIncome),
				CategoryID:      pkg.PTR(int64(200)), // 200 เป็น category ประเภท expense
			},
			setupMock: func(repo *domain.TransactionRepositoryMock, cache *domain.TransactionCacheRepositoryMock, account *domain.AccountRepositoryMock, category *domain.CategoryRepositoryMock) {
				repo.On("GetByID", mock.Anything, uint(9)).Return(&domain.Transaction{
					ID:              9,
					TransactionType: domain.TransactionTypeExpense,
					AccountID:       pkg.PTR(int64(16)),
					CategoryID:      pkg.PTR(int64(200)),
				}, nil)
				category.On("GetByID", mock.Anything, uint(200)).Return(&domain.Category{ID: 200, Type: domain.TransactionTypeExpense}, nil)
				// repo.Update ต้องไม่ถูกเรียก
			},
			expectedError: true,
			expectedErrIs: domain.ErrCategoryTypeMismatch,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			mockRepo := new(domain.TransactionRepositoryMock)
			mockCache := new(domain.TransactionCacheRepositoryMock)
			mockGemini := new(domain.GeminiSlipRepositoryMock)
			mockAccount := new(domain.AccountRepositoryMock)
			mockCategory := new(domain.CategoryRepositoryMock)
			mockLogger := logger.NewNopLogger()

			ctx := context.Background()

			tt.setupMock(mockRepo, mockCache, mockAccount, mockCategory)

			uc := usecase.NewTransactionUsecase(mockRepo, mockCache, mockGemini, mockAccount, mockCategory, nil, nil, mockLogger)

			// Act
			result, err := uc.UpdateTransaction(ctx, tt.id, tt.input)

			// Assert
			if tt.expectedError {
				assert.Nil(t, result)
				assert.Error(t, err)
				if tt.expectedErrIs != nil {
					assert.ErrorIs(t, err, tt.expectedErrIs)
				}
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
			}

			mockRepo.AssertExpectations(t)
			mockCache.AssertExpectations(t)
			mockAccount.AssertExpectations(t)
			mockCategory.AssertExpectations(t)
		})
	}
}

func TestSyncTransaction(t *testing.T) {
	ctx := context.Background()
	fakeBytes := []byte("fake-image-data")
	aiDate := "2026-12-13 15:04:05"
	mockTime, _ := timeutil.ParseAISlipTime(aiDate)
	ownerAliases := []string{"jaruvat", "จารุวัฒน์"}
	dimeAccounts := []domain.Account{
		{ID: 1, Name: "Dime Save", MatchingKeywords: domain.StringSlice{"Dime! Save", "Dime Save", "Dime", "KKP", "เกียรตินาคินภัทร"}, IsActive: true},
		{ID: 2, Name: "Dime FCD", MatchingKeywords: domain.StringSlice{"Dime! FCD", "Dime FCD", "FCD"}, IsActive: true},
		{ID: 3, Name: "Dime USD", MatchingKeywords: domain.StringSlice{"Dime! USD", "Dime USD"}, IsActive: true},
		{ID: 4, Name: "SCB", MatchingKeywords: domain.StringSlice{"SCB EASY", "SCB", "ไทยพาณิชย์"}, IsActive: true},
	}

	tests := []struct {
		name           string
		imageBytes     []byte
		localImageName string
		setupMock      func(repo *domain.TransactionRepositoryMock, cache *domain.TransactionCacheRepositoryMock, gemini *domain.GeminiSlipRepositoryMock, account *domain.AccountRepositoryMock, fxMock *domain.ExchangeRateProviderMock)
		expectedAssert func(t *testing.T, result *domain.Transaction, err error)
	}{
		{
			name:           "1. Early Short-Circuit - ไฟล์เคยประมวลผลแล้วใน Redis",
			imageBytes:     fakeBytes,
			localImageName: "already_done.jpg",
			setupMock: func(
				repo *domain.TransactionRepositoryMock,
				cache *domain.TransactionCacheRepositoryMock,
				gemini *domain.GeminiSlipRepositoryMock,
				account *domain.AccountRepositoryMock,
				fxMock *domain.ExchangeRateProviderMock,
			) {
				cache.On("CheckFileExists", ctx, "already_done.jpg").Return(true, nil)
			},
			expectedAssert: func(t *testing.T, result *domain.Transaction, err error) {
				assert.NoError(t, err)
				assert.Nil(t, result)
			},
		},
		{
			name:           "2. DB Fallback Short-Circuit - Redis error แต่พบไฟล์ซ้ำใน DB (ไม่เรียก Gemini)",
			imageBytes:     fakeBytes,
			localImageName: "already_in_db.jpg",
			setupMock: func(
				repo *domain.TransactionRepositoryMock,
				cache *domain.TransactionCacheRepositoryMock,
				gemini *domain.GeminiSlipRepositoryMock,
				account *domain.AccountRepositoryMock,
				fxMock *domain.ExchangeRateProviderMock,
			) {
				cache.On("CheckFileExists", ctx, "already_in_db.jpg").Return(false, errors.New("redis down"))
				repo.On("ExistsByLocalImageName", ctx, "already_in_db.jpg").Return(true, nil)
				cache.On("SetFileCache", ctx, "already_in_db.jpg").Return(nil)
			},
			expectedAssert: func(t *testing.T, result *domain.Transaction, err error) {
				assert.NoError(t, err)
				assert.Nil(t, result)
			},
		},
		{
			name:           "3. Fail-Fast DB Down - GetAllActive ล้มเหลวก่อนเรียก Gemini (ไม่เสียโควตา AI)",
			imageBytes:     fakeBytes,
			localImageName: "db_down_slip.jpg",
			setupMock: func(
				repo *domain.TransactionRepositoryMock,
				cache *domain.TransactionCacheRepositoryMock,
				gemini *domain.GeminiSlipRepositoryMock,
				account *domain.AccountRepositoryMock,
				fxMock *domain.ExchangeRateProviderMock,
			) {
				cache.On("CheckFileExists", ctx, "db_down_slip.jpg").Return(false, nil)
				repo.On("ExistsByLocalImageName", ctx, "db_down_slip.jpg").Return(false, nil)
				account.On("GetAllActive", ctx).Return(nil, domain.ErrInternalDB)
			},
			expectedAssert: func(t *testing.T, result *domain.Transaction, err error) {
				assert.ErrorIs(t, err, domain.ErrInternalDB)
				assert.Nil(t, result)
			},
		},
		{
			name:           "4. In-Flight Lock Contention - Request ซ้ำวิ่งเข้ามาชนระหว่างประมวลผล (ไม่เรียก Gemini)",
			imageBytes:     fakeBytes,
			localImageName: "inflight_slip.jpg",
			setupMock: func(
				repo *domain.TransactionRepositoryMock,
				cache *domain.TransactionCacheRepositoryMock,
				gemini *domain.GeminiSlipRepositoryMock,
				account *domain.AccountRepositoryMock,
				fxMock *domain.ExchangeRateProviderMock,
			) {
				cache.On("CheckFileExists", ctx, "inflight_slip.jpg").Return(false, nil)
				repo.On("ExistsByLocalImageName", ctx, "inflight_slip.jpg").Return(false, nil)
				account.On("GetAllActive", ctx).Return([]domain.Account{}, nil)
				cache.On("AcquireFileLock", ctx, "inflight_slip.jpg", 60*time.Second).Return(false, nil)
			},
			expectedAssert: func(t *testing.T, result *domain.Transaction, err error) {
				assert.ErrorIs(t, err, domain.ErrSlipProcessingInFlight)
				assert.Nil(t, result)
			},
		},
		{
			name:           "5. Gemini Extraction Failed - ส่งหา AI แล้วพัง (ต้องปลด In-Flight Lock เสมอ)",
			imageBytes:     fakeBytes,
			localImageName: "new_slip.jpg",
			setupMock: func(
				repo *domain.TransactionRepositoryMock,
				cache *domain.TransactionCacheRepositoryMock,
				gemini *domain.GeminiSlipRepositoryMock,
				account *domain.AccountRepositoryMock,
				fxMock *domain.ExchangeRateProviderMock,
			) {
				cache.On("CheckFileExists", ctx, "new_slip.jpg").Return(false, nil)
				repo.On("ExistsByLocalImageName", ctx, "new_slip.jpg").Return(false, nil)
				account.On("GetAllActive", ctx).Return([]domain.Account{}, nil)
				cache.On("AcquireFileLock", ctx, "new_slip.jpg", 60*time.Second).Return(true, nil)
				cache.On("ReleaseFileLock", ctx, "new_slip.jpg").Return(nil)
				gemini.On("ExtractData", ctx, fakeBytes).Return(nil, domain.ErrGeminiUnavailable)
			},
			expectedAssert: func(t *testing.T, result *domain.Transaction, err error) {
				assert.ErrorIs(t, err, domain.ErrGeminiUnavailable)
				assert.Nil(t, result)
			},
		},
		{
			name:           "6. Success Path - สลิป THB ปกติ (ล้างทั้ง monthly และ yearly cache)",
			imageBytes:     fakeBytes,
			localImageName: "perfact_slip.jpg",
			setupMock: func(
				repo *domain.TransactionRepositoryMock,
				cache *domain.TransactionCacheRepositoryMock,
				gemini *domain.GeminiSlipRepositoryMock,
				account *domain.AccountRepositoryMock,
				fxMock *domain.ExchangeRateProviderMock,
			) {
				cache.On("CheckFileExists", ctx, "perfact_slip.jpg").Return(false, nil)
				repo.On("ExistsByLocalImageName", ctx, "perfact_slip.jpg").Return(false, nil)
				account.On("GetAllActive", ctx).Return([]domain.Account{}, nil)
				cache.On("AcquireFileLock", ctx, "perfact_slip.jpg", 60*time.Second).Return(true, nil)
				cache.On("ReleaseFileLock", ctx, "perfact_slip.jpg").Return(nil)

				mockSlipData := &domain.GeminiSlipData{
					Amount:       200,
					Currency:     "THB",
					SenderName:   "ja",
					ReceiverName: "Gash mach",
					TransTime:    aiDate,
				}
				gemini.On("ExtractData", ctx, fakeBytes).Return(mockSlipData, nil)

				expectedTx := &domain.Transaction{
					Amount:          200,
					TransactionType: "expense",
					SenderName:      "ja",
					ReceiverName:    "Gash mach",
					Note:            "",
					LocalImageName:  "perfact_slip.jpg",
					Source:          domain.TransactionSourceSlip,
					TransactionDate: mockTime,
				}
				repo.On("Insert", ctx, expectedTx).Return(nil)

				cache.On("SetFileCache", ctx, "perfact_slip.jpg").Return(nil)
				cache.On("InvalidateCache", ctx, "summary:monthly:2026-12").Return(nil)
				cache.On("InvalidateCache", ctx, "summary:yearly:2026").Return(nil)
			},
			expectedAssert: func(t *testing.T, result *domain.Transaction, err error) {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.Equal(t, float64(200), result.Amount)
				assert.Equal(t, "expense", result.TransactionType)
			},
		},
		{
			name:           "7. Phase A0 - Dime! ซื้อหุ้นสหรัฐ USD ไม่มีเรตบนสลิป -> ดึง FX Provider แปลงเป็น THB + Note + จับคู่ Dime FCD",
			imageBytes:     fakeBytes,
			localImageName: "dime_tsm_usd.jpg",
			setupMock: func(
				repo *domain.TransactionRepositoryMock,
				cache *domain.TransactionCacheRepositoryMock,
				gemini *domain.GeminiSlipRepositoryMock,
				account *domain.AccountRepositoryMock,
				fxMock *domain.ExchangeRateProviderMock,
			) {
				cache.On("CheckFileExists", ctx, "dime_tsm_usd.jpg").Return(false, nil)
				repo.On("ExistsByLocalImageName", ctx, "dime_tsm_usd.jpg").Return(false, nil)
				account.On("GetAllActive", ctx).Return(dimeAccounts, nil)
				cache.On("AcquireFileLock", ctx, "dime_tsm_usd.jpg", 60*time.Second).Return(true, nil)
				cache.On("ReleaseFileLock", ctx, "dime_tsm_usd.jpg").Return(nil)

				mockSlipData := &domain.GeminiSlipData{
					Amount:       8.87,
					Currency:     "USD",
					ExchangeRate: 0,
					SummaryNote:  "ซื้อ TSM",
					SenderName:   "Jaruvat Seesuwan",
					ReceiverName: "TSM",
					AppName:      "Dime! FCD - USD",
					TransTime:    aiDate,
				}
				gemini.On("ExtractData", ctx, fakeBytes).Return(mockSlipData, nil)
				fxMock.On("GetRate", ctx, "USD", "THB", mockTime).Return(33.98, nil)

				expectedTx := &domain.Transaction{
					Amount:          301.40,
					TransactionType: domain.TransactionTypeExpense,
					SenderName:      "Jaruvat Seesuwan",
					ReceiverName:    "TSM",
					Note:            "ซื้อ TSM ($8.87 @33.98)",
					AccountID:       pkg.PTR(int64(2)), // Dime FCD wins over Dime
					LocalImageName:  "dime_tsm_usd.jpg",
					Source:          domain.TransactionSourceSlip,
					TransactionDate: mockTime,
				}
				repo.On("Insert", ctx, expectedTx).Return(nil)
				cache.On("SetFileCache", ctx, "dime_tsm_usd.jpg").Return(nil)
				cache.On("InvalidateCache", ctx, "summary:monthly:2026-12").Return(nil)
				cache.On("InvalidateCache", ctx, "summary:yearly:2026").Return(nil)
			},
			expectedAssert: func(t *testing.T, result *domain.Transaction, err error) {
				assert.NoError(t, err)
				if assert.NotNil(t, result) {
					assert.InDelta(t, 301.40, result.Amount, 0.0001)
					assert.Equal(t, "ซื้อ TSM ($8.87 @33.98)", result.Note)
					assert.Equal(t, domain.TransactionTypeExpense, result.TransactionType)
					if assert.NotNil(t, result.AccountID) {
						assert.Equal(t, int64(2), *result.AccountID)
					}
				}
			},
		},
		{
			name:           "8. Phase A0 - Dime! ซื้อทองคำ MTS-GOLD (THB) ไม่เรียก FX Provider และจับคู่ Dime Save",
			imageBytes:     fakeBytes,
			localImageName: "dime_gold_thb.jpg",
			setupMock: func(
				repo *domain.TransactionRepositoryMock,
				cache *domain.TransactionCacheRepositoryMock,
				gemini *domain.GeminiSlipRepositoryMock,
				account *domain.AccountRepositoryMock,
				fxMock *domain.ExchangeRateProviderMock,
			) {
				cache.On("CheckFileExists", ctx, "dime_gold_thb.jpg").Return(false, nil)
				repo.On("ExistsByLocalImageName", ctx, "dime_gold_thb.jpg").Return(false, nil)
				account.On("GetAllActive", ctx).Return(dimeAccounts, nil)
				cache.On("AcquireFileLock", ctx, "dime_gold_thb.jpg", 60*time.Second).Return(true, nil)
				cache.On("ReleaseFileLock", ctx, "dime_gold_thb.jpg").Return(nil)

				mockSlipData := &domain.GeminiSlipData{
					Amount:       999.69,
					Currency:     "THB",
					ExchangeRate: 33.98,
					SummaryNote:  "ซื้อ MTS-GOLD",
					SenderName:   "นายจารุวัฒน์ ส.",
					ReceiverName: "MTS-GOLD",
					AppName:      "Dime! Save",
					TransTime:    aiDate,
				}
				gemini.On("ExtractData", ctx, fakeBytes).Return(mockSlipData, nil)

				expectedTx := &domain.Transaction{
					Amount:          999.69,
					TransactionType: domain.TransactionTypeExpense,
					SenderName:      "นายจารุวัฒน์ ส.",
					ReceiverName:    "MTS-GOLD",
					Note:            "ซื้อ MTS-GOLD",
					AccountID:       pkg.PTR(int64(1)),
					LocalImageName:  "dime_gold_thb.jpg",
					Source:          domain.TransactionSourceSlip,
					TransactionDate: mockTime,
				}
				repo.On("Insert", ctx, expectedTx).Return(nil)
				cache.On("SetFileCache", ctx, "dime_gold_thb.jpg").Return(nil)
				cache.On("InvalidateCache", ctx, "summary:monthly:2026-12").Return(nil)
				cache.On("InvalidateCache", ctx, "summary:yearly:2026").Return(nil)
			},
			expectedAssert: func(t *testing.T, result *domain.Transaction, err error) {
				assert.NoError(t, err)
				if assert.NotNil(t, result) {
					assert.Equal(t, 999.69, result.Amount)
					assert.Equal(t, "ซื้อ MTS-GOLD", result.Note)
					assert.Equal(t, domain.TransactionTypeExpense, result.TransactionType)
					if assert.NotNil(t, result.AccountID) {
						assert.Equal(t, int64(1), *result.AccountID)
					}
				}
			},
		},
		{
			name:           "9. Phase A0 - สลิป USD ที่มีเรตบนสลิปอยู่แล้ว ใช้เรตบนสลิปตรงๆ ไม่เรียก FX Provider",
			imageBytes:     fakeBytes,
			localImageName: "dime_usd_with_rate.jpg",
			setupMock: func(
				repo *domain.TransactionRepositoryMock,
				cache *domain.TransactionCacheRepositoryMock,
				gemini *domain.GeminiSlipRepositoryMock,
				account *domain.AccountRepositoryMock,
				fxMock *domain.ExchangeRateProviderMock,
			) {
				cache.On("CheckFileExists", ctx, "dime_usd_with_rate.jpg").Return(false, nil)
				repo.On("ExistsByLocalImageName", ctx, "dime_usd_with_rate.jpg").Return(false, nil)
				account.On("GetAllActive", ctx).Return(dimeAccounts, nil)
				cache.On("AcquireFileLock", ctx, "dime_usd_with_rate.jpg", 60*time.Second).Return(true, nil)
				cache.On("ReleaseFileLock", ctx, "dime_usd_with_rate.jpg").Return(nil)

				mockSlipData := &domain.GeminiSlipData{
					Amount:       10.00,
					Currency:     "USD",
					ExchangeRate: 34.50,
					SummaryNote:  "ซื้อ V",
					SenderName:   "Jaruvat",
					ReceiverName: "V",
					AppName:      "Dime! USD",
					TransTime:    aiDate,
				}
				gemini.On("ExtractData", ctx, fakeBytes).Return(mockSlipData, nil)

				expectedTx := &domain.Transaction{
					Amount:          345.00,
					TransactionType: domain.TransactionTypeExpense,
					SenderName:      "Jaruvat",
					ReceiverName:    "V",
					Note:            "ซื้อ V ($10.00 @34.50)",
					AccountID:       pkg.PTR(int64(3)),
					LocalImageName:  "dime_usd_with_rate.jpg",
					Source:          domain.TransactionSourceSlip,
					TransactionDate: mockTime,
				}
				repo.On("Insert", ctx, expectedTx).Return(nil)
				cache.On("SetFileCache", ctx, "dime_usd_with_rate.jpg").Return(nil)
				cache.On("InvalidateCache", ctx, "summary:monthly:2026-12").Return(nil)
				cache.On("InvalidateCache", ctx, "summary:yearly:2026").Return(nil)
			},
			expectedAssert: func(t *testing.T, result *domain.Transaction, err error) {
				assert.NoError(t, err)
				if assert.NotNil(t, result) {
					assert.Equal(t, 345.00, result.Amount)
					assert.Equal(t, "ซื้อ V ($10.00 @34.50)", result.Note)
				}
			},
		},
		{
			name:           "10. Failed Insert to DB (Duplicate Constraint) - คืน domain.ErrDuplicateRequest",
			imageBytes:     fakeBytes,
			localImageName: "perfect_slip.jpg",
			setupMock: func(
				repo *domain.TransactionRepositoryMock,
				cache *domain.TransactionCacheRepositoryMock,
				gemini *domain.GeminiSlipRepositoryMock,
				account *domain.AccountRepositoryMock,
				fxMock *domain.ExchangeRateProviderMock,
			) {
				cache.On("CheckFileExists", ctx, "perfect_slip.jpg").Return(false, nil)
				repo.On("ExistsByLocalImageName", ctx, "perfect_slip.jpg").Return(false, nil)
				account.On("GetAllActive", ctx).Return([]domain.Account{}, nil)
				cache.On("AcquireFileLock", ctx, "perfect_slip.jpg", 60*time.Second).Return(true, nil)
				cache.On("ReleaseFileLock", ctx, "perfect_slip.jpg").Return(nil)

				mockSlipData := &domain.GeminiSlipData{
					Amount:       200,
					Currency:     "THB",
					SenderName:   "ja",
					ReceiverName: "Gash mach",
					TransTime:    aiDate,
				}
				gemini.On("ExtractData", ctx, fakeBytes).Return(mockSlipData, nil)

				expectedTx := &domain.Transaction{
					Amount:          200,
					TransactionType: "expense",
					SenderName:      "ja",
					ReceiverName:    "Gash mach",
					LocalImageName:  "perfect_slip.jpg",
					Source:          domain.TransactionSourceSlip,
					TransactionDate: mockTime,
				}
				repo.On("Insert", ctx, expectedTx).Return(domain.ErrDuplicateRequest)
			},
			expectedAssert: func(t *testing.T, result *domain.Transaction, err error) {
				assert.ErrorIs(t, err, domain.ErrDuplicateRequest)
				assert.Nil(t, result)
			},
		},
		{
			name:           "11. Transfer Auto-Destination - โอนจาก SCB ไป Dime Save เติมทั้ง from และ to อัตโนมัติ",
			imageBytes:     fakeBytes,
			localImageName: "scb_to_dime_save.jpg",
			setupMock: func(
				repo *domain.TransactionRepositoryMock,
				cache *domain.TransactionCacheRepositoryMock,
				gemini *domain.GeminiSlipRepositoryMock,
				account *domain.AccountRepositoryMock,
				fxMock *domain.ExchangeRateProviderMock,
			) {
				cache.On("CheckFileExists", ctx, "scb_to_dime_save.jpg").Return(false, nil)
				repo.On("ExistsByLocalImageName", ctx, "scb_to_dime_save.jpg").Return(false, nil)
				account.On("GetAllActive", ctx).Return(dimeAccounts, nil)
				cache.On("AcquireFileLock", ctx, "scb_to_dime_save.jpg", 60*time.Second).Return(true, nil)
				cache.On("ReleaseFileLock", ctx, "scb_to_dime_save.jpg").Return(nil)

				mockSlipData := &domain.GeminiSlipData{
					Amount:             5000,
					Currency:           "THB",
					SenderName:         "นายจารุวัฒน์ ส.",
					ReceiverName:       "นายจารุวัฒน์ ส.",
					AppName:            "SCB EASY",
					DestinationAppName: "เกียรตินาคินภัทร",
					TransTime:          aiDate,
				}
				gemini.On("ExtractData", ctx, fakeBytes).Return(mockSlipData, nil)

				expectedTx := &domain.Transaction{
					Amount:          5000,
					TransactionType: domain.TransactionTypeTransfer,
					SenderName:      "นายจารุวัฒน์ ส.",
					ReceiverName:    "นายจารุวัฒน์ ส.",
					FromAccountID:   pkg.PTR(int64(4)), // SCB
					ToAccountID:     pkg.PTR(int64(1)), // Dime Save
					LocalImageName:  "scb_to_dime_save.jpg",
					Source:          domain.TransactionSourceSlip,
					TransactionDate: mockTime,
				}
				repo.On("Insert", ctx, expectedTx).Return(nil)
				cache.On("SetFileCache", ctx, "scb_to_dime_save.jpg").Return(nil)
				cache.On("InvalidateCache", ctx, "summary:monthly:2026-12").Return(nil)
				cache.On("InvalidateCache", ctx, "summary:yearly:2026").Return(nil)
			},
			expectedAssert: func(t *testing.T, result *domain.Transaction, err error) {
				assert.NoError(t, err)
				if assert.NotNil(t, result) {
					assert.Equal(t, domain.TransactionTypeTransfer, result.TransactionType)
					assert.Equal(t, pkg.PTR(int64(4)), result.FromAccountID)
					assert.Equal(t, pkg.PTR(int64(1)), result.ToAccountID)
				}
			},
		},
		{
			name:           "12. Transfer FX Exchange - ใบเสร็จแลกเงิน Dime Save -> Dime FCD เติมทั้ง from และ to อัตโนมัติ",
			imageBytes:     fakeBytes,
			localImageName: "dime_fx_exchange.jpg",
			setupMock: func(
				repo *domain.TransactionRepositoryMock,
				cache *domain.TransactionCacheRepositoryMock,
				gemini *domain.GeminiSlipRepositoryMock,
				account *domain.AccountRepositoryMock,
				fxMock *domain.ExchangeRateProviderMock,
			) {
				cache.On("CheckFileExists", ctx, "dime_fx_exchange.jpg").Return(false, nil)
				repo.On("ExistsByLocalImageName", ctx, "dime_fx_exchange.jpg").Return(false, nil)
				account.On("GetAllActive", ctx).Return(dimeAccounts, nil)
				cache.On("AcquireFileLock", ctx, "dime_fx_exchange.jpg", 60*time.Second).Return(true, nil)
				cache.On("ReleaseFileLock", ctx, "dime_fx_exchange.jpg").Return(nil)

				mockSlipData := &domain.GeminiSlipData{
					Amount:             3310,
					Currency:           "THB",
					ExchangeRate:       33.10,
					SenderName:         "Jaruvat",
					ReceiverName:       "Jaruvat",
					AppName:            "Dime! Save",
					DestinationAppName: "Dime! FCD - USD",
					TransTime:          aiDate,
				}
				gemini.On("ExtractData", ctx, fakeBytes).Return(mockSlipData, nil)

				expectedTx := &domain.Transaction{
					Amount:          3310,
					TransactionType: domain.TransactionTypeTransfer,
					SenderName:      "Jaruvat",
					ReceiverName:    "Jaruvat",
					FromAccountID:   pkg.PTR(int64(1)), // Dime Save
					ToAccountID:     pkg.PTR(int64(2)), // Dime FCD
					LocalImageName:  "dime_fx_exchange.jpg",
					Source:          domain.TransactionSourceSlip,
					TransactionDate: mockTime,
				}
				repo.On("Insert", ctx, expectedTx).Return(nil)
				cache.On("SetFileCache", ctx, "dime_fx_exchange.jpg").Return(nil)
				cache.On("InvalidateCache", ctx, "summary:monthly:2026-12").Return(nil)
				cache.On("InvalidateCache", ctx, "summary:yearly:2026").Return(nil)
			},
			expectedAssert: func(t *testing.T, result *domain.Transaction, err error) {
				assert.NoError(t, err)
				if assert.NotNil(t, result) {
					assert.Equal(t, domain.TransactionTypeTransfer, result.TransactionType)
					assert.Equal(t, pkg.PTR(int64(1)), result.FromAccountID)
					assert.Equal(t, pkg.PTR(int64(2)), result.ToAccountID)
				}
			},
		},
		{
			name:           "13. Income External Fallback - เงินเข้าจาก K PLUS เข้าบัญชี SCB อัตโนมัติ",
			imageBytes:     fakeBytes,
			localImageName: "income_kplus_to_scb.jpg",
			setupMock: func(
				repo *domain.TransactionRepositoryMock,
				cache *domain.TransactionCacheRepositoryMock,
				gemini *domain.GeminiSlipRepositoryMock,
				account *domain.AccountRepositoryMock,
				fxMock *domain.ExchangeRateProviderMock,
			) {
				cache.On("CheckFileExists", ctx, "income_kplus_to_scb.jpg").Return(false, nil)
				repo.On("ExistsByLocalImageName", ctx, "income_kplus_to_scb.jpg").Return(false, nil)
				account.On("GetAllActive", ctx).Return(dimeAccounts, nil)
				cache.On("AcquireFileLock", ctx, "income_kplus_to_scb.jpg", 60*time.Second).Return(true, nil)
				cache.On("ReleaseFileLock", ctx, "income_kplus_to_scb.jpg").Return(nil)

				mockSlipData := &domain.GeminiSlipData{
					Amount:             25000,
					Currency:           "THB",
					SenderName:         "บริษัท ABC จำกัด",
					ReceiverName:       "นายจารุวัฒน์ ส.",
					AppName:            "K PLUS",
					DestinationAppName: "",
					TransTime:          aiDate,
				}
				gemini.On("ExtractData", ctx, fakeBytes).Return(mockSlipData, nil)

				expectedTx := &domain.Transaction{
					Amount:          25000,
					TransactionType: domain.TransactionTypeIncome,
					SenderName:      "บริษัท ABC จำกัด",
					ReceiverName:    "นายจารุวัฒน์ ส.",
					AccountID:       pkg.PTR(int64(4)), // SCB fallback
					LocalImageName:  "income_kplus_to_scb.jpg",
					Source:          domain.TransactionSourceSlip,
					TransactionDate: mockTime,
				}
				repo.On("Insert", ctx, expectedTx).Return(nil)
				cache.On("SetFileCache", ctx, "income_kplus_to_scb.jpg").Return(nil)
				cache.On("InvalidateCache", ctx, "summary:monthly:2026-12").Return(nil)
				cache.On("InvalidateCache", ctx, "summary:yearly:2026").Return(nil)
			},
			expectedAssert: func(t *testing.T, result *domain.Transaction, err error) {
				assert.NoError(t, err)
				if assert.NotNil(t, result) {
					assert.Equal(t, domain.TransactionTypeIncome, result.TransactionType)
					assert.Equal(t, pkg.PTR(int64(4)), result.AccountID)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(domain.TransactionRepositoryMock)
			mockCache := new(domain.TransactionCacheRepositoryMock)
			mockGemini := new(domain.GeminiSlipRepositoryMock)
			mockAccount := new(domain.AccountRepositoryMock)
			mockFX := new(domain.ExchangeRateProviderMock)
			mockLogger := logger.NewNopLogger()

			tt.setupMock(mockRepo, mockCache, mockGemini, mockAccount, mockFX)

			txUsecase := usecase.NewTransactionUsecase(mockRepo, mockCache, mockGemini, mockAccount, nil, mockFX, ownerAliases, mockLogger)

			result, err := txUsecase.SyncTransaction(ctx, tt.imageBytes, tt.localImageName)

			tt.expectedAssert(t, result, err)

			mockRepo.AssertExpectations(t)
			mockCache.AssertExpectations(t)
			mockGemini.AssertExpectations(t)
			mockAccount.AssertExpectations(t)
			mockFX.AssertExpectations(t)
		})
	}
}

func TestParseVoiceExpense(t *testing.T) {
	ctx := context.Background()
	expenseCategories := []domain.Category{
		{ID: 3, Name: "อาหารและเครื่องดื่ม", Type: domain.TransactionTypeExpense, IconKey: "utensils", ColorHex: "#EF4444"},
		{ID: 7, Name: "การเดินทาง", Type: domain.TransactionTypeExpense, IconKey: "car", ColorHex: "#3B82F6"},
	}

	tests := []struct {
		name           string
		transcript     string
		setupMock      func(catRepo *domain.CategoryRepositoryMock, geminiRepo *domain.GeminiSlipRepositoryMock)
		expectedAssert func(t *testing.T, draft *domain.VoiceExpenseDraft, err error)
	}{
		{
			name:       "1. Success - matches valid expense category and rounds amount",
			transcript: "  ซื้อกาแฟเย็น 65.50 บาท  ",
			setupMock: func(catRepo *domain.CategoryRepositoryMock, geminiRepo *domain.GeminiSlipRepositoryMock) {
				catRepo.On("GetByType", ctx, domain.TransactionTypeExpense).Return(expenseCategories, nil)
				geminiRepo.On("ParseVoiceExpense", ctx, "ซื้อกาแฟเย็น 65.50 บาท", expenseCategories).Return(&domain.GeminiVoiceData{
					Amount:     65.504,
					Note:       " กาแฟเย็น ",
					CategoryID: 3,
				}, nil)
			},
			expectedAssert: func(t *testing.T, draft *domain.VoiceExpenseDraft, err error) {
				assert.NoError(t, err)
				if assert.NotNil(t, draft) {
					assert.Equal(t, 65.50, draft.Amount)
					assert.Equal(t, "กาแฟเย็น", draft.Note)
					assert.Equal(t, "ซื้อกาแฟเย็น 65.50 บาท", draft.RawTranscript)
					if assert.NotNil(t, draft.Category) {
						assert.Equal(t, int64(3), draft.Category.ID)
						assert.Equal(t, "อาหารและเครื่องดื่ม", draft.Category.Name)
					}
				}
			},
		},
		{
			name:       "2. Hallucinated category_id falls back to nil category",
			transcript: "ซื้อของใช้ 120",
			setupMock: func(catRepo *domain.CategoryRepositoryMock, geminiRepo *domain.GeminiSlipRepositoryMock) {
				catRepo.On("GetByType", ctx, domain.TransactionTypeExpense).Return(expenseCategories, nil)
				geminiRepo.On("ParseVoiceExpense", ctx, "ซื้อของใช้ 120", expenseCategories).Return(&domain.GeminiVoiceData{
					Amount:     120,
					Note:       "ของใช้",
					CategoryID: 999,
				}, nil)
			},
			expectedAssert: func(t *testing.T, draft *domain.VoiceExpenseDraft, err error) {
				assert.NoError(t, err)
				if assert.NotNil(t, draft) {
					assert.Equal(t, 120.0, draft.Amount)
					assert.Nil(t, draft.Category)
				}
			},
		},
		{
			name:       "3. Zero or missing amount returns ErrVoiceParseFailed",
			transcript: "ซื้อกาแฟเย็น",
			setupMock: func(catRepo *domain.CategoryRepositoryMock, geminiRepo *domain.GeminiSlipRepositoryMock) {
				catRepo.On("GetByType", ctx, domain.TransactionTypeExpense).Return(expenseCategories, nil)
				geminiRepo.On("ParseVoiceExpense", ctx, "ซื้อกาแฟเย็น", expenseCategories).Return(&domain.GeminiVoiceData{
					Amount:     0,
					Note:       "กาแฟเย็น",
					CategoryID: 3,
				}, nil)
			},
			expectedAssert: func(t *testing.T, draft *domain.VoiceExpenseDraft, err error) {
				assert.ErrorIs(t, err, domain.ErrVoiceParseFailed)
				assert.Nil(t, draft)
			},
		},
		{
			name:       "4. Whitespace-only transcript returns ErrInvalidInput without calling Gemini",
			transcript: "   ",
			setupMock:  func(catRepo *domain.CategoryRepositoryMock, geminiRepo *domain.GeminiSlipRepositoryMock) {},
			expectedAssert: func(t *testing.T, draft *domain.VoiceExpenseDraft, err error) {
				assert.ErrorIs(t, err, domain.ErrInvalidInput)
				assert.Nil(t, draft)
			},
		},
		{
			name:       "5. Gemini quota exhausted propagates error",
			transcript: "ข้าวผัด 55",
			setupMock: func(catRepo *domain.CategoryRepositoryMock, geminiRepo *domain.GeminiSlipRepositoryMock) {
				catRepo.On("GetByType", ctx, domain.TransactionTypeExpense).Return(expenseCategories, nil)
				geminiRepo.On("ParseVoiceExpense", ctx, "ข้าวผัด 55", expenseCategories).Return(nil, domain.ErrGeminiQuotaExhausted)
			},
			expectedAssert: func(t *testing.T, draft *domain.VoiceExpenseDraft, err error) {
				assert.ErrorIs(t, err, domain.ErrGeminiQuotaExhausted)
				assert.Nil(t, draft)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockCatRepo := new(domain.CategoryRepositoryMock)
			mockGemini := new(domain.GeminiSlipRepositoryMock)
			mockLogger := logger.NewNopLogger()

			tt.setupMock(mockCatRepo, mockGemini)

			txUsecase := usecase.NewTransactionUsecase(nil, nil, mockGemini, nil, mockCatRepo, nil, nil, mockLogger)

			draft, err := txUsecase.ParseVoiceExpense(ctx, tt.transcript)

			tt.expectedAssert(t, draft, err)
			mockCatRepo.AssertExpectations(t)
			mockGemini.AssertExpectations(t)
		})
	}
}
