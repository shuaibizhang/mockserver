USE mockserver;

DROP TABLE IF EXISTS `resp_rule`;

CREATE TABLE `resp_rule` (
  `id` BIGINT(20) UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '自增id',
  `module_id` INT(11) NOT NULL DEFAULT '0' COMMENT '服务ID, 关联tb_module#id',
  `interface_id` INT(11) NOT NULL DEFAULT '0' COMMENT '关联tb_interface#id',
  `status_code` INT(11) NOT NULL DEFAULT '0' COMMENT '状态码',
  `delay` INT(11) NOT NULL DEFAULT '0' COMMENT '延时:单位毫秒',
  `resp` LONGTEXT COLLATE utf8_bin COMMENT '返回结果',
  `created_user` VARCHAR(128) CHARACTER SET utf8mb4 COLLATE utf8mb4_bin NOT NULL DEFAULT '""' COMMENT '创建用户',
  `updated_user` VARCHAR(128) CHARACTER SET utf8mb4 COLLATE utf8mb4_bin NOT NULL DEFAULT '""' COMMENT '更新用户',
  `created_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '更新时间',
  `status` INT(11) NOT NULL DEFAULT '0' COMMENT '0 启动 1禁用 2 删除',
  `name` VARCHAR(128) COLLATE utf8_bin NOT NULL DEFAULT '' COMMENT '规则名称',
  `is_send` INT(11) DEFAULT NULL,
  `type` INT(11) NOT NULL DEFAULT '0',
  PRIMARY KEY (`id`)
) ENGINE=INNODB AUTO_INCREMENT=636 DEFAULT CHARSET=utf8 COLLATE=utf8_bin COMMENT='数据表';
