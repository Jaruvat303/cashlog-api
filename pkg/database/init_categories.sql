-- คำสั่งสำหรับเติมข้อมูลประเภทรายรับ-รายจ่ายเริ่มต้น (Master Data) ทั้งหมด 43 รายการ
-- 1. Idempotent rename จาก 7 ชื่อหมวดหมู่เดิม (ก่อน PR #19) เพื่อป้องกัน ON CONFLICT (name) สร้างแถวซ้ำบน Production
UPDATE categories SET name = 'เงินบริจาคและทำบุญ', updated_at = CURRENT_TIMESTAMP
WHERE name = 'เงินบริการและทำบุญ' AND NOT EXISTS (SELECT 1 FROM categories WHERE name = 'เงินบริจาคและทำบุญ');

UPDATE categories SET name = 'วัตถุดิบเข้าบ้าน', updated_at = CURRENT_TIMESTAMP
WHERE name = 'ค่าของชำและวัตถุดิบเข้าบ้าน' AND NOT EXISTS (SELECT 1 FROM categories WHERE name = 'วัตถุดิบเข้าบ้าน');

UPDATE categories SET name = 'เดินทางและขนส่งสาธารณะ', updated_at = CURRENT_TIMESTAMP
WHERE name = 'ค่าเดินทางและขนส่งสาธารณะ' AND NOT EXISTS (SELECT 1 FROM categories WHERE name = 'เดินทางและขนส่งสาธารณะ');

UPDATE categories SET name = 'น้ำมันและดูแลรักษารถ', updated_at = CURRENT_TIMESTAMP
WHERE name = 'ค่าน้ำมันและดูแลรักษารถ' AND NOT EXISTS (SELECT 1 FROM categories WHERE name = 'น้ำมันและดูแลรักษารถ');

UPDATE categories SET name = 'ที่อยู่อาศัย (ค่าเช่า/ผ่อนบ้าน)', updated_at = CURRENT_TIMESTAMP
WHERE name = 'ค่าที่อยู่อาศัย (ค่าเช่า/ผ่อนบ้าน)' AND NOT EXISTS (SELECT 1 FROM categories WHERE name = 'ที่อยู่อาศัย (ค่าเช่า/ผ่อนบ้าน)');

UPDATE categories SET name = 'อินเทอร์เน็ตและโทรศัพท์', updated_at = CURRENT_TIMESTAMP
WHERE name = 'ค่าอินเทอร์เน็ตและโทรศัพท์' AND NOT EXISTS (SELECT 1 FROM categories WHERE name = 'อินเทอร์เน็ตและโทรศัพท์');

UPDATE categories SET name = 'ปาร์ตี้และสังสรรค์', updated_at = CURRENT_TIMESTAMP
WHERE name = 'สังสรรค์และปาร์ตี้' AND NOT EXISTS (SELECT 1 FROM categories WHERE name = 'ปาร์ตี้และสังสรรค์');

-- 2. เติมหมวดหมู่มาตรฐาน 43 รายการ และเติม icon_key/color_hex เฉพาะแถวที่ยังว่างอยู่ (ไม่ทับค่าที่ user ปรับแต่งเอง)
INSERT INTO categories (name, type, icon_key, color_hex, created_at, updated_at) VALUES
-- ==========================================
-- หน้าจอรายจ่าย (Expense) - 29 รายการ
-- ==========================================
('ไม่ระบุประเภท', 'expense', 'question-fill', '#64748B', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('อาหารและเครื่องดื่ม', 'expense', 'restaurant-fill', '#EF4444', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('ของทานเล่นและคาเฟ่', 'expense', 'cup-fill', '#F97316', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('วัตถุดิบเข้าบ้าน', 'expense', 'shopping-bag-3-fill', '#FBBF24', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('เดินทางและขนส่งสาธารณะ', 'expense', 'bus-fill', '#3B82F6', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('น้ำมันและดูแลรักษารถ', 'expense', 'car-fill', '#1E3A8A', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('ที่อยู่อาศัย (ค่าเช่า/ผ่อนบ้าน)', 'expense', 'home-4-fill', '#78350F', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('ค่าน้ำและค่าไฟฟ้า', 'expense', 'flashlight-fill', '#F59E0B', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('อินเทอร์เน็ตและโทรศัพท์', 'expense', 'wifi-fill', '#60A5FA', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('เสื้อแฟชั่นและเครื่องแต่งกาย', 'expense', 't-shirt-fill', '#EC4899', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('สกินแคร์และเครื่องสำอาง', 'expense', 'sparkles-fill', '#F472B6', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('สตรีมมิ่งและความบันเทิง', 'expense', 'clapperboard-fill', '#8B5CF6', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('ปาร์ตี้และสังสรรค์', 'expense', 'goblet-fill', '#D97706', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('ท่องเที่ยวและโรงแรม', 'expense', 'plane-fill', '#14B8A6', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('ค่ารักษาพยาบาลและยา', 'expense', 'capsule-fill', '#E11D48', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('เบี้ยประกัน (ชีวิต/สุขภาพ/รถ)', 'expense', 'shield-check-fill', '#4B5563', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('การศึกษาและพัฒนาตนเอง', 'expense', 'book-open-fill', '#6B7280', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('อุปกรณ์ไอทีและแกดเจ็ต', 'expense', 'computer-fill', '#0F172A', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('ของใช้สัตว์เลี้ยง', 'expense', 'footprint-fill', '#9A3412', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('เงินบริจาคและทำบุญ', 'expense', 'heart-3-fill', '#F43F5E', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('รายจ่ายเบ็ดเตล็ดอื่น ๆ', 'expense', 'archive-fill', '#9CA3AF', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('หนี้และผ่อนบัตรเครดิต', 'expense', 'bank-card-fill', '#B91C1C', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('ภาษีและธรรมเนียมราชการ', 'expense', 'government-fill', '#57534E', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('ของขวัญและงานเลี้ยง', 'expense', 'gift-2-fill', '#DB2777', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('เลี้ยงดูบุตร/ครอบครัว', 'expense', 'parent-fill', '#7C3AED', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('ลงทุน (หุ้น/กองทุน)', 'expense', 'stock-fill', '#0891B2', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('หวยและการพนัน', 'expense', 'ticket-2-fill', '#B45309', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('จอดรถ/ทางด่วน/ค่าปรับ', 'expense', 'parking-box-fill', '#475569', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('ซ่อมบ้าน/เครื่องใช้ไฟฟ้า', 'expense', 'hammer-fill', '#92400E', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('ธรรมเนียมธนาคาร/โอนเงิน', 'expense', 'bank-fill', '#334155', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),

-- ==========================================
-- หน้าจอรายรับ (Income) - 13 รายการ
-- ==========================================
('เงินเดือนประจำ', 'income', 'wallet-3-fill', '#22C55E', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('โบนัสและเงินรางวัล', 'income', 'gift-fill', '#10B981', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('งานฟรีแลนซ์และพาร์ทไทม์', 'income', 'tools-fill', '#84CC16', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('ธุรกิจส่วนตัว / ค้าขาย', 'income', 'store-2-fill', '#06B6D4', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('เงินปันผลจากการลงทุน', 'income', 'line-chart-fill', '#2563EB', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('กำไรจากการขายสินทรัพย์', 'income', 'trophy-fill', '#1D4ED8', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('ค่าเช่ารับ (อสังหาริมทรัพย์)', 'income', 'key-2-fill', '#EA580C', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('เงินช่วยเหลือ / เงินจากครอบครัว', 'income', 'hand-heart-fill', '#A855F7', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('เครดิตเงินคืน / แคชแบ็ก', 'income', 'coins-fill', '#EAB308', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('รายรับอื่น ๆ', 'income', 'money-dollar-circle-fill', '#71717A', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('เงินคืนภาษี', 'income', 'refund-2-fill', '#059669', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('ดอกเบี้ยเงินฝาก/พันธบัตร', 'income', 'percent-fill', '#15803D', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('ขายของมือสอง/เศษวัสดุ', 'income', 'recycle-fill', '#65A30D', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)

ON CONFLICT (name)
DO UPDATE SET
    icon_key = COALESCE(NULLIF(categories.icon_key, ''), EXCLUDED.icon_key),
    color_hex = COALESCE(NULLIF(categories.color_hex, ''), EXCLUDED.color_hex),
    updated_at = CURRENT_TIMESTAMP
WHERE
    NULLIF(categories.icon_key, '') IS NULL
    OR NULLIF(categories.color_hex, '') IS NULL;
