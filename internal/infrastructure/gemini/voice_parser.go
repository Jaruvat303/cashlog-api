package gemini

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/Jaruvat303/cashlog/internal/domain"
	"google.golang.org/genai"
)

func buildVoiceParsePrompt(transcript string, categories []domain.Category) string {
	var catBuilder strings.Builder
	for _, cat := range categories {
		fmt.Fprintf(&catBuilder, "- ID: %d | ชื่อหมวดหมู่: %s\n", cat.ID, cat.Name)
	}
	categoryList := catBuilder.String()
	if categoryList == "" {
		categoryList = "(ไม่มีรายการหมวดหมู่)"
	}

	return fmt.Sprintf(`คุณคือระบบแยกข้อมูลรายจ่ายจากคำพูดภาษาไทย (หรือไทยปนอังกฤษ) ของผู้ใช้

ข้อความจากคำพูด:
"""%s"""

รายการหมวดหมู่รายจ่ายที่มีในระบบ:
%s
ให้ดึงข้อมูลต่อไปนี้เป็น JSON:
- amount: จำนวนเงินรายจ่ายรวม (ตัวเลขล้วน ไม่มีคอมม่าหรือหน่วยบาท เช่น 65 หรือ 125.50)
  - หากคำพูดมีการคูณหรือจำนวนชิ้น เช่น "ซื้อน้ำ 2 ขวด ขวดละ 15 บาท" ให้คำนวณยอดรวมเป็น 30
  - หากคำพูดเป็นตัวเลขภาษาไทย เช่น "สามสิบห้า" หรือ "ร้อยยี่สิบ" ให้แปลงเป็นตัวเลข 35 หรือ 120
  - หากไม่มีจำนวนเงินหรือตีความราคาไม่ได้เลย ให้ตอบ 0 (ห้ามเดาราคาเองเด็ดขาด)
- note: ชื่อรายการสินค้า/บริการแบบสั้นกระชับ (เช่น "กาแฟเย็น", "ข้าวผัดกุ้ง", "ค่าวินมอเตอร์ไซค์")
  - ตัดคำเชื่อมฟุ่มเฟือยออก เช่น "ฉันซื้อ", "ซื้อ", "จ่ายค่า", "ในราคา", "ราคา", "บาท"
  - หากไม่มีชื่อรายการชัดเจน ให้ตอบ ""
- category_id: เลือก ID (จำนวนเต็ม) ของหมวดหมู่ที่เหมาะสมที่สุดเพียง 1 รายการจาก "รายการหมวดหมู่รายจ่ายที่มีในระบบ" ด้านบนเท่านั้น
  - ห้ามสร้าง ID เองนอกเหนือจากรายการที่ให้มาเด็ดขาด
  - หากไม่แน่ใจหรือไม่มีหมวดหมู่ใดตรงเลย ให้ตอบ 0`, transcript, categoryList)
}

var voiceResponseSchema = &genai.Schema{
	Type: genai.TypeObject,
	Properties: map[string]*genai.Schema{
		"amount":      {Type: genai.TypeNumber},
		"note":        {Type: genai.TypeString},
		"category_id": {Type: genai.TypeInteger},
	},
	Required: []string{"amount", "note", "category_id"},
}

// ParseVoiceExpense ส่งข้อความที่ถอดจากเสียงพูดพร้อมรายการหมวดหมู่รายจ่ายไปให้ Gemini แยกข้อมูล
func (c *Client) ParseVoiceExpense(ctx context.Context, transcript string, categories []domain.Category) (*domain.GeminiVoiceData, error) {
	temp := float32(0.0)

	config := &genai.GenerateContentConfig{
		ResponseMIMEType: "application/json",
		ResponseSchema:   voiceResponseSchema,
		Temperature:      &temp,
	}

	contents := []*genai.Content{
		{
			Role: genai.RoleUser,
			Parts: []*genai.Part{
				{Text: buildVoiceParsePrompt(transcript, categories)},
			},
		},
	}

	resp, err := c.genaiClient.Models.GenerateContent(ctx, c.modelName, contents, config)
	if err != nil {
		errStr := err.Error()
		if strings.Contains(errStr, "RESOURCE_EXHAUSTED") ||
			strings.Contains(errStr, "QUOTA_LIMIT_EXCEEDED") ||
			strings.Contains(errStr, "credits are depleted") ||
			strings.Contains(errStr, "429") {
			return nil, fmt.Errorf("%w: %v", domain.ErrGeminiQuotaExhausted, err)
		}
		return nil, fmt.Errorf("%w: %v", domain.ErrGeminiUnavailable, err)
	}

	if resp == nil || resp.Text() == "" {
		return nil, domain.ErrGeminiEmptyResponse
	}

	var data domain.GeminiVoiceData
	if err := json.Unmarshal([]byte(resp.Text()), &data); err != nil {
		return nil, fmt.Errorf("%w: %v", domain.ErrVoiceParseFailed, err)
	}

	return &data, nil
}
