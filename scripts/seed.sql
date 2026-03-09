-- Seed data for video-hub development

-- Admin user (password: admin123)
INSERT INTO sys_user (username, password_hash, nickname, email, phone, status) VALUES
('admin', '$2a$10$BBzEiw572EV4ocWX2trz4uQsat.Xtxspw2WROqLCT.V.LU3hjJv4K', '超级管理员', 'admin@video-hub.dev', '13800000000', 1);

-- Roles
INSERT INTO sys_role (name, code, sort, status) VALUES
('超级管理员', 'super_admin', 1, 1),
('审核员', 'reviewer', 2, 1),
('运营', 'operator', 3, 1);

-- Assign admin to super_admin role
INSERT INTO sys_user_role (user_id, role_id) VALUES (1, 1);

-- Menu tree
-- Level 1: Directories
INSERT INTO sys_menu (id, parent_id, name, type, path, icon, sort, perms, status) VALUES
(1,  0, '视频管理', 1, '/videos',     'video',     1, '', 1),
(2,  0, '审核管理', 1, '/review',     'check',     2, '', 1),
(3,  0, '创作者管理', 1, '/creators', 'user',      3, '', 1),
(4,  0, '系统管理', 1, '/system',     'setting',   4, '', 1),
(5,  0, '数据统计', 1, '/dashboard',  'dashboard', 5, '', 1),
(6,  0, '日志管理', 1, '/logs',       'log',       6, '', 1);

-- Level 2: Menus
INSERT INTO sys_menu (id, parent_id, name, type, path, icon, sort, perms, status) VALUES
(10, 1, '视频列表', 2, '/videos/list',       '', 1, '', 1),
(20, 2, '审核工作台', 2, '/review/tasks',    '', 1, '', 1),
(30, 3, '创作者列表', 2, '/creators/list',   '', 1, '', 1),
(40, 4, '用户管理', 2, '/system/users',      '', 1, '', 1),
(41, 4, '角色管理', 2, '/system/roles',      '', 2, '', 1),
(42, 4, '菜单管理', 2, '/system/menus',      '', 3, '', 1),
(50, 5, '统计概览', 2, '/dashboard/stats',   '', 1, '', 1),
(60, 6, '操作日志', 2, '/logs/op',           '', 1, '', 1),
(61, 6, '登录日志', 2, '/logs/login',        '', 2, '', 1);

-- Level 3: Buttons (permissions)
INSERT INTO sys_menu (id, parent_id, name, type, path, icon, sort, perms, status) VALUES
-- Video permissions
(101, 10, '视频查询', 3, '', '', 1, 'video:list:query', 1),
(102, 10, '视频详情', 3, '', '', 2, 'video:detail:query', 1),
(103, 10, '视频状态', 3, '', '', 3, 'video:status:update', 1),
-- Review permissions
(201, 20, '审核查询', 3, '', '', 1, 'review:task:query', 1),
(202, 20, '审核通过', 3, '', '', 2, 'review:task:approve', 1),
(203, 20, '审核驳回', 3, '', '', 3, 'review:task:reject', 1),
-- Creator permissions
(301, 30, '创作者查询', 3, '', '', 1, 'creator:list:query', 1),
(302, 30, '创作者状态', 3, '', '', 2, 'creator:status:update', 1),
-- User permissions
(401, 40, '用户查询', 3, '', '', 1, 'user:list:query', 1),
(402, 40, '用户新增', 3, '', '', 2, 'user:list:create', 1),
(403, 40, '用户编辑', 3, '', '', 3, 'user:list:update', 1),
(404, 40, '用户删除', 3, '', '', 4, 'user:list:delete', 1),
-- Role permissions
(411, 41, '角色查询', 3, '', '', 1, 'role:list:query', 1),
(412, 41, '角色新增', 3, '', '', 2, 'role:list:create', 1),
(413, 41, '角色编辑', 3, '', '', 3, 'role:list:update', 1),
(414, 41, '角色删除', 3, '', '', 4, 'role:list:delete', 1),
-- Menu permissions
(421, 42, '菜单查询', 3, '', '', 1, 'menu:list:query', 1),
(422, 42, '菜单新增', 3, '', '', 2, 'menu:list:create', 1),
(423, 42, '菜单编辑', 3, '', '', 3, 'menu:list:update', 1),
(424, 42, '菜单删除', 3, '', '', 4, 'menu:list:delete', 1),
-- Dashboard permissions
(501, 50, '统计查询', 3, '', '', 1, 'dashboard:stat:query', 1),
-- Log permissions
(601, 60, '操作日志查询', 3, '', '', 1, 'oplog:list:query', 1),
(611, 61, '登录日志查询', 3, '', '', 1, 'loginlog:list:query', 1);

-- Role-menu bindings: super_admin gets all menus
INSERT INTO sys_role_menu (role_id, menu_id)
SELECT 1, id FROM sys_menu;

-- Role-menu bindings: reviewer gets review + video query
INSERT INTO sys_role_menu (role_id, menu_id) VALUES
(2, 2), (2, 20), (2, 201), (2, 202), (2, 203),
(2, 1), (2, 10), (2, 101), (2, 102);

-- Role-menu bindings: operator gets video + creator + dashboard
INSERT INTO sys_role_menu (role_id, menu_id) VALUES
(3, 1), (3, 10), (3, 101), (3, 102), (3, 103),
(3, 3), (3, 30), (3, 301), (3, 302),
(3, 5), (3, 50), (3, 501);

-- Sample creators
INSERT INTO creator (username, nickname, avatar_url, phone, status) VALUES
('creator1', '创作者一号', 'https://example.com/avatar1.jpg', '13900000001', 1),
('creator2', '创作者二号', 'https://example.com/avatar2.jpg', '13900000002', 1);

-- Sample videos
INSERT INTO video (s3_key, file_url, file_name, file_size, mime_type, title, description, thumbnail_url, duration, tags, status, creator_id) VALUES
('videos/source/1/abc/test1.mp4', 'http://localhost:9000/video-hub/videos/source/1/abc/test1.mp4', 'test1.mp4', 10485760, 'video/mp4', '测试视频一', '这是一个测试视频', 'http://localhost:9000/video-hub/thumbs/1.jpg', 120, '{搞笑,日常}', 1, 1),
('videos/source/2/def/test2.mp4', 'http://localhost:9000/video-hub/videos/source/2/def/test2.mp4', 'test2.mp4', 20971520, 'video/mp4', '测试视频二', '另一个测试视频', 'http://localhost:9000/video-hub/thumbs/2.jpg', 300, '{教程}', 1, 2);

-- Update creator video counts
UPDATE creator SET video_count = 1 WHERE id IN (1, 2);

-- Reset sequences to avoid conflicts
SELECT setval('sys_menu_id_seq', (SELECT MAX(id) FROM sys_menu));
