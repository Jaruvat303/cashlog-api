package gemini

import (
	"testing"

	"github.com/Jaruvat303/cashlog/internal/domain"
	"github.com/stretchr/testify/assert"
)

func TestBuildVoiceParsePrompt(t *testing.T) {
	t.Run("includes transcript and all expense categories", func(t *testing.T) {
		categories := []domain.Category{
			{ID: 3, Name: "อาหารและเครื่องดื่ม", Type: domain.TransactionTypeExpense},
			{ID: 7, Name: "การเดินทาง", Type: domain.TransactionTypeExpense},
		}

		prompt := buildVoiceParsePrompt("ซื้อกาแฟเย็น 65 บาท", categories)

		assert.Contains(t, prompt, `"""ซื้อกาแฟเย็น 65 บาท"""`)
		assert.Contains(t, prompt, "- ID: 3 | ชื่อหมวดหมู่: อาหารและเครื่องดื่ม")
		assert.Contains(t, prompt, "- ID: 7 | ชื่อหมวดหมู่: การเดินทาง")
		assert.Contains(t, prompt, "ห้ามสร้าง ID เองนอกเหนือจากรายการที่ให้มาเด็ดขาด")
	})

	t.Run("handles empty category list gracefully", func(t *testing.T) {
		prompt := buildVoiceParsePrompt("จ่ายค่าข้าว 50", nil)

		assert.Contains(t, prompt, "(ไม่มีรายการหมวดหมู่)")
		assert.Contains(t, prompt, "จ่ายค่าข้าว 50")
	})
}
