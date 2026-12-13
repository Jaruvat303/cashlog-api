# CashLog API

Backend สำหรับบันทึกรายรับ-รายจ่ายส่วนตัว อ่านสลิปโอนเงินด้วย Gemini AI OCR แล้วจำแนกประเภทธุรกรรมอัตโนมัติ

## Language

**Owner Alias**:
ชื่อ (ไทยหรืออังกฤษ) ของเจ้าของบัญชีเองที่ใช้เทียบกับชื่อผู้ส่ง/ผู้รับบนสลิป เพื่อจำแนกว่าธุรกรรมเป็น income/expense/transfer (BR-1) ตั้งค่าผ่าน `OWNER_NAME_ALIASES`
_Avoid_: ชื่อเจ้าของ, owner name

**Transfer**:
ธุรกรรมย้ายเงินระหว่าง 2 บัญชีที่เจ้าของเดียวกันเป็นเจ้าของทั้งคู่ เก็บเป็น Transaction แถวเดียว ใช้ `from_account_id`/`to_account_id` แทน `account_id` ไม่มี category ผูกอยู่
_Avoid_: ย้ายเงิน (ใช้ได้ในบทสนทนา แต่ในโค้ด/เอกสารใช้ Transfer)
