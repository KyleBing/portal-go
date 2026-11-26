-- password_vault: 用户自己的账号密码条目，password_enc 为 AES-256-GCM 密文
CREATE TABLE IF NOT EXISTS `password_vault` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `uid` int(11) NOT NULL COMMENT '用户 ID',
  `name` varchar(100) NOT NULL DEFAULT '' COMMENT '名称',
  `website` varchar(500) NOT NULL DEFAULT '' COMMENT '网址',
  `username` varchar(200) NOT NULL DEFAULT '' COMMENT '账号',
  `password_enc` text NULL COMMENT '加密后的密码',
  `group_name` varchar(50) NOT NULL DEFAULT '' COMMENT '分组',
  `note` text NULL COMMENT '备注',
  `date_create` datetime NULL COMMENT '创建时间',
  `date_modify` datetime NULL COMMENT '修改时间',
  PRIMARY KEY (`id`),
  KEY `idx_password_vault_uid` (`uid`, `group_name`),
  CONSTRAINT `password_vault_uid` FOREIGN KEY (`uid`) REFERENCES `users` (`uid`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;
