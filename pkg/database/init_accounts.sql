-- คำสั่งสำหรับเติมข้อมูลบัญชีเริ่มต้น 4 บัญชีมาตรฐาน (Master Data — รันเฉพาะตอนตาราง accounts ยังว่างอยู่)

INSERT INTO accounts (name, account_type, opening_balance, matching_keywords, bank_icon, is_active, created_at, updated_at) VALUES
('SCB', 'bank', 0, '["SCB EASY","SCB","ไทยพาณิชย์"]'::jsonb, 'scb', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('Dime Save', 'bank', 0, '["Dime! Save","Dime Save","Dime","KKP","เกียรตินาคินภัทร"]'::jsonb, 'dime', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('Dime FCD', 'bank', 0, '["Dime! FCD","Dime FCD","FCD"]'::jsonb, 'dime', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('Dime USD', 'investment', 0, '["Dime! USD","Dime USD"]'::jsonb, 'dime', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)

ON CONFLICT (name) DO NOTHING;
