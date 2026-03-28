USE mockserver;

DROP TABLE IF EXISTS `interface`;

CREATE TABLE `interface` (
  `id` BIGINT(20) UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '自增id',
  `url` VARCHAR(1024) COLLATE utf8mb4_bin NOT NULL DEFAULT '""' COMMENT '接口名',
  `method` VARCHAR(64) COLLATE utf8mb4_bin NOT NULL DEFAULT '""' COMMENT '请求方式: post/get/put/delete/thrift',
  `name` VARCHAR(64) COLLATE utf8mb4_bin NOT NULL DEFAULT '""' COMMENT '描述',
  `module_id` INT(11) NOT NULL DEFAULT '0' COMMENT '服务ID, 关联tb_module#id',
  `headers` TEXT COLLATE utf8mb4_bin COMMENT 'headers信息',
  `status` INT(11) NOT NULL DEFAULT '0' COMMENT '状态, 0:启用,1:删除',
  `created_user` VARCHAR(128) COLLATE utf8mb4_bin NOT NULL DEFAULT '""' COMMENT '创建用户',
  `updated_user` VARCHAR(128) COLLATE utf8mb4_bin NOT NULL DEFAULT '""' COMMENT '更新用户',
  `created_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '更新时间',
  `request` TEXT COLLATE utf8mb4_bin NOT NULL,
  `response` TEXT COLLATE utf8mb4_bin NOT NULL,
  `trace` VARCHAR(64) COLLATE utf8mb4_bin NOT NULL DEFAULT '' COMMENT 'trace信息，例如$.req.trace.log_id',
  `caller` VARCHAR(64) COLLATE utf8mb4_bin NOT NULL DEFAULT '' COMMENT 'caller信息，例如$.req.trace.log_id',
  `spand` VARCHAR(64) COLLATE utf8mb4_bin DEFAULT '',
  PRIMARY KEY (`id`)
) ENGINE=INNODB AUTO_INCREMENT=7236 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='接口表';
