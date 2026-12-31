package domain

import "errors"

// ประกาศตัวแปร Error ที่อาจเกิดขึ้นได้ในระบบธุรกิจของเรา
var (
	ErrNotFound             = errors.New("data not found")
	ErrDuplicateRequest     = errors.New("duplicate request detected")
	ErrInvalidInput         = errors.New("invalid input parameters")
	ErrInternalDB           = errors.New("internal database error")
	ErrContextCanceled      = errors.New("request canceled by user")
	ErrTimeout              = errors.New("database query timeout exceeded")
	ErrGeminiQuotaExhausted = errors.New("gemini_quota_exhausted") // Billing หมด / ติด Quota 429
	ErrGeminiUnavailable    = errors.New("gemini_unavailable")     // Gemini Service ล่ม / ติด 5xx
	ErrGeminiEmptyResponse  = errors.New("gemini_empty_response")  // AI ไม่ตอบกลับมา
	ErrSlipParseFailed      = errors.New("slip_parse_failed")      // Unmarshal JSON จาก AI ไม่ผ่าน
	ErrVoiceParseFailed     = errors.New("voice_parse_failed")     // ไม่สามารถแยกจำนวนเงินหรือข้อมูลรายการจากคำพูดได้

	ErrAccountInactive               = errors.New("account_inactive")                  // อ้างอิง account ที่ is_active=false
	ErrTransferSameAccount           = errors.New("transfer_same_account")             // from_account_id == to_account_id
	ErrCategoryNotAllowedForTransfer = errors.New("category_not_allowed_for_transfer") // ส่ง category_id มาตอนสร้าง transfer
	ErrCategoryTypeMismatch          = errors.New("category_type_mismatch")            // Category.Type ไม่ตรงกับ transaction_type
	ErrInvalidColorHex               = errors.New("invalid_color_hex")                 // color_hex ไม่ใช่ # ตามด้วยเลขฐาน 16 จำนวน 6 หลัก (Ticket 05)

	ErrTransferAccountsRequired     = errors.New("transfer_accounts_required")      // แปลง transaction_type เป็น transfer ต้องส่ง from_account_id และ to_account_id มาพร้อมกัน (Ticket 04)
	ErrAccountRequiredForConversion = errors.New("account_required_for_conversion") // แปลง transaction_type เป็น income/expense ต้องมี account_id ที่ใช้ได้ (ใหม่ หรือของเดิมที่ compatible) (Ticket 04)
	ErrSlipProcessingInFlight       = errors.New("slip_processing_in_flight")       // สลิปชื่อไฟล์เดียวกันกำลังถูกประมวลผลโดย request อื่นอยู่ (Bug #2 in-flight lock)
)
