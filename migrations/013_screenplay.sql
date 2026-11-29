-- screenplay: 用户剧本，content 为类 Fountain 纯文本标记
CREATE TABLE IF NOT EXISTS `screenplay` (
  `id` int(11) NOT NULL AUTO_INCREMENT,
  `uid` int(11) NOT NULL COMMENT '用户 ID',
  `title` varchar(200) NOT NULL DEFAULT '' COMMENT '剧名',
  `author` varchar(200) NOT NULL DEFAULT '' COMMENT '编剧',
  `genre` varchar(100) NOT NULL DEFAULT '' COMMENT '类型',
  `status` varchar(20) NOT NULL DEFAULT '' COMMENT '状态：构思/大纲/初稿/修改/定稿',
  `logline` varchar(500) NOT NULL DEFAULT '' COMMENT '一句话梗概',
  `synopsis` text NULL COMMENT '故事简介',
  `contact` varchar(500) NOT NULL DEFAULT '' COMMENT '联系方式',
  `content` mediumtext NULL COMMENT '剧本正文',
  `word_count` int(11) NOT NULL DEFAULT 0 COMMENT '字数',
  `scene_count` int(11) NOT NULL DEFAULT 0 COMMENT '场次数',
  `date_create` datetime NULL COMMENT '创建时间',
  `date_modify` datetime NULL COMMENT '修改时间',
  PRIMARY KEY (`id`),
  KEY `idx_screenplay_uid` (`uid`, `date_modify`),
  CONSTRAINT `screenplay_uid` FOREIGN KEY (`uid`) REFERENCES `users` (`uid`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;
