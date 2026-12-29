package gemini

import (
	"testing"
	"time"

	"github.com/Jaruvat303/cashlog/pkg/timeutil"
	"github.com/stretchr/testify/assert"
)

func TestBuildSlipScanPrompt_DynamicYear(t *testing.T) {
	t.Run("2027 uses Buddhist year 2570 and short year 70", func(t *testing.T) {
		now := time.Date(2027, time.January, 1, 9, 0, 0, 0, timeutil.BangKokLoc)
		prompt := buildSlipScanPrompt(now)

		assert.Contains(t, prompt, "อ้างอิงปีปัจจุบัน พ.ศ. 2570 / ค.ศ. 2027")
		assert.Contains(t, prompt, "ปี 2570 ต้องแปลงเป็น 2027, ปี 2569 แปลงเป็น 2026")
		assert.Contains(t, prompt, `"6 ก.ค. 70 18:30 น."   -> trans_time: "2027-07-06 18:30:00"`)
		assert.Contains(t, prompt, `"06 ก.ค. 2570 18:30"   -> trans_time: "2027-07-06 18:30:00"`)
		assert.Contains(t, prompt, `"06 Jul 2027, 18:30:15" -> trans_time: "2027-07-06 18:30:15"`)
		assert.Contains(t, prompt, `"2027/07/06 18:30"      -> trans_time: "2027-07-06 18:30:00"`)
		assert.Contains(t, prompt, "destination_app_name")
		assert.Contains(t, prompt, "บัญชีรับเงิน")
	})

	t.Run("2026 uses Buddhist year 2569 and short year 69", func(t *testing.T) {
		now := time.Date(2026, time.December, 29, 12, 0, 0, 0, timeutil.BangKokLoc)
		prompt := buildSlipScanPrompt(now)

		assert.Contains(t, prompt, "อ้างอิงปีปัจจุบัน พ.ศ. 2569 / ค.ศ. 2026")
		assert.Contains(t, prompt, "ปี 2569 ต้องแปลงเป็น 2026, ปี 2568 แปลงเป็น 2025")
		assert.Contains(t, prompt, `"6 ก.ค. 69 18:30 น."   -> trans_time: "2026-07-06 18:30:00"`)
	})
}
