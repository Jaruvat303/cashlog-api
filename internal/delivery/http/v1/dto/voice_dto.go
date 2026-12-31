package dto

import "github.com/Jaruvat303/cashlog/internal/domain"

// ParseVoiceInput คือ DTO สำหรับรับข้อความที่แปลงจากเสียงพูด (STT) บนเครื่องผู้ใช้
type ParseVoiceInput struct {
	Transcript string `json:"transcript" validate:"required,min=1,max=300" example:"ซื้อกาแฟเย็น 65 บาท"`
}

// VoiceDraftResponse คือ DTO สำหรับส่งผลลัพธ์ Draft รายจ่ายกลับไปให้ Client พรีวิวก่อนบันทึกจริง
type VoiceDraftResponse struct {
	Amount        float64                  `json:"amount" example:"65"`
	Note          string                   `json:"note" example:"กาแฟเย็น"`
	Category      *TransactionCategoryInfo `json:"category"`
	RawTranscript string                   `json:"raw_transcript" example:"ซื้อกาแฟเย็น 65 บาท"`
}

// MapToVoiceDraftResponse แปลง Domain VoiceExpenseDraft เป็น DTO ขาออก
func MapToVoiceDraftResponse(draft *domain.VoiceExpenseDraft) VoiceDraftResponse {
	var categoryInfo *TransactionCategoryInfo
	if draft.Category != nil && draft.Category.ID != 0 {
		categoryInfo = &TransactionCategoryInfo{
			ID:       draft.Category.ID,
			Name:     draft.Category.Name,
			Type:     draft.Category.Type,
			IconKey:  draft.Category.IconKey,
			ColorHex: draft.Category.ColorHex,
		}
	}

	return VoiceDraftResponse{
		Amount:        draft.Amount,
		Note:          draft.Note,
		Category:      categoryInfo,
		RawTranscript: draft.RawTranscript,
	}
}
