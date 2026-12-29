package database

import (
	"context"
	"strings"
	"testing"

	"github.com/Jaruvat303/cashlog/internal/domain"
	"github.com/Jaruvat303/cashlog/pkg/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	gormLogger "gorm.io/gorm/logger"
)

func newSeedTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: gormLogger.Default.LogMode(gormLogger.Silent),
	})
	require.NoError(t, err)

	sqlDB, err := db.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)

	err = db.AutoMigrate(&domain.Account{}, &domain.Category{})
	require.NoError(t, err)

	return db
}

func TestSeedAccounts_SkipsWhenTableAlreadyPopulated(t *testing.T) {
	db := newSeedTestDB(t)
	ctx := context.Background()

	customAcc := domain.Account{
		Name:             "Dime Save",
		AccountType:      "bank",
		OpeningBalance:   10000,
		MatchingKeywords: domain.StringSlice{"Dime! Save", "Dime Save"},
		BankIcon:         "dime",
		IsActive:         true,
	}
	require.NoError(t, db.Create(&customAcc).Error)

	// Because accounts table already has rows, SeedAccounts must skip init_accounts.sql
	// completely — neither resurrecting default accounts nor overwriting user keywords.
	err := SeedAccounts(ctx, db, logger.NewNopLogger())
	require.NoError(t, err)

	var accounts []domain.Account
	require.NoError(t, db.Find(&accounts).Error)
	require.Len(t, accounts, 1)
	assert.Equal(t, "Dime Save", accounts[0].Name)
	assert.Equal(t, domain.StringSlice{"Dime! Save", "Dime Save"}, accounts[0].MatchingKeywords)
}

func TestInitAccountsSQL_UsesDoNothing(t *testing.T) {
	assert.Contains(t, initAccountsSQL, "ON CONFLICT (name) DO NOTHING")
	assert.NotContains(t, strings.ToUpper(initAccountsSQL), "DO UPDATE")
	assert.NotContains(t, initAccountsSQL, ", 5000,")
	assert.Contains(t, initAccountsSQL, "('SCB',")
	assert.Contains(t, initAccountsSQL, "('Dime Save',")
	assert.Contains(t, initAccountsSQL, "('Dime FCD',")
	assert.Contains(t, initAccountsSQL, "('Dime USD',")
}

func TestSeedCategories_RenamesLegacyBackfillsMissingAndPreservesCustomValues(t *testing.T) {
	db := newSeedTestDB(t)
	ctx := context.Background()

	legacyRenames := map[string]string{
		"เงินบริการและทำบุญ":                 "เงินบริจาคและทำบุญ",
		"ค่าของชำและวัตถุดิบเข้าบ้าน":        "วัตถุดิบเข้าบ้าน",
		"ค่าเดินทางและขนส่งสาธารณะ":          "เดินทางและขนส่งสาธารณะ",
		"ค่าน้ำมันและดูแลรักษารถ":            "น้ำมันและดูแลรักษารถ",
		"ค่าที่อยู่อาศัย (ค่าเช่า/ผ่อนบ้าน)": "ที่อยู่อาศัย (ค่าเช่า/ผ่อนบ้าน)",
		"ค่าอินเทอร์เน็ตและโทรศัพท์":         "อินเทอร์เน็ตและโทรศัพท์",
		"สังสรรค์และปาร์ตี้":                 "ปาร์ตี้และสังสรรค์",
	}

	// Simulate a pre-PR#19 / pre-PR#20 Production DB:
	// - 7 legacy names with blank icon_key & color_hex
	// - 1 existing category customized by the user (must NOT be overwritten)
	// - 1 existing category with blank icon_key & color_hex (must be backfilled)
	legacyIDs := make(map[string]int64, len(legacyRenames))
	for oldName, newName := range legacyRenames {
		cat := domain.Category{
			Name:     oldName,
			Type:     "expense",
			IconKey:  "",
			ColorHex: "",
		}
		require.NoError(t, db.Create(&cat).Error)
		legacyIDs[newName] = cat.ID
	}

	customized := domain.Category{
		Name:     "อาหารและเครื่องดื่ม",
		Type:     "expense",
		IconKey:  "bowl-fill",
		ColorHex: "#112233",
	}
	require.NoError(t, db.Create(&customized).Error)

	partiallyBlank := domain.Category{
		Name:     "ของทานเล่นและคาเฟ่",
		Type:     "expense",
		IconKey:  "custom-cup",
		ColorHex: "",
	}
	require.NoError(t, db.Create(&partiallyBlank).Error)

	// Run SeedCategories twice to verify full idempotency across Cloud Run restarts.
	require.NoError(t, SeedCategories(ctx, db, logger.NewNopLogger()))
	require.NoError(t, SeedCategories(ctx, db, logger.NewNopLogger()))

	var allCategories []domain.Category
	require.NoError(t, db.Find(&allCategories).Error)
	assert.Len(t, allCategories, 43, "should contain exactly the 43 standard categories with no duplicates")

	byName := make(map[string]domain.Category, len(allCategories))
	for _, c := range allCategories {
		byName[c.Name] = c
	}

	for oldName, newName := range legacyRenames {
		_, stillHasOld := byName[oldName]
		assert.False(t, stillHasOld, "legacy category name %q should have been renamed", oldName)

		renamed, ok := byName[newName]
		require.True(t, ok, "renamed category %q must exist", newName)
		assert.Equal(t, legacyIDs[newName], renamed.ID, "renamed category %q must keep its original primary key", newName)
		assert.NotEmpty(t, renamed.IconKey, "renamed category %q must have icon_key backfilled", newName)
		assert.NotEmpty(t, renamed.ColorHex, "renamed category %q must have color_hex backfilled", newName)
	}

	// User-customized category must stay untouched.
	customAfter := byName["อาหารและเครื่องดื่ม"]
	assert.Equal(t, customized.ID, customAfter.ID)
	assert.Equal(t, "bowl-fill", customAfter.IconKey)
	assert.Equal(t, "#112233", customAfter.ColorHex)

	// Partially blank category must preserve existing icon_key while backfilling missing color_hex.
	partialAfter := byName["ของทานเล่นและคาเฟ่"]
	assert.Equal(t, partiallyBlank.ID, partialAfter.ID)
	assert.Equal(t, "custom-cup", partialAfter.IconKey)
	assert.Equal(t, "#F97316", partialAfter.ColorHex)
}
