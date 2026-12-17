-- คำสั่งสำหรับเติมข้อมูลบัญชีเริ่มต้น (Master Data — รันเฉพาะตอนตาราง accounts ยังว่างอยู่)

INSERT INTO accounts (name, account_type, opening_balance, matching_keywords, bank_icon, is_active, created_at, updated_at) VALUES
('ใช้จ่าย', 'bank', 5000, '["SCB","ไทยพาณิชย์"]'::jsonb, 'scb', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('ลงทุน', 'bank', 5000, '["Dime","เกียรตินาคินภัทร"]'::jsonb, 'dime', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)

ON CONFLICT (name) DO NOTHING;
