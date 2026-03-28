USE mockserver;

DROP TABLE IF EXISTS `req_rule`;

CREATE TABLE `req_rule` (
  `id` BIGINT(20) UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '自增id',
  `module_id` INT(11) NOT NULL DEFAULT '0' COMMENT '服务ID, 关联tb_module#id',
  `interface_id` INT(11) NOT NULL DEFAULT '0' COMMENT '关联tb_interface#id',
  `name` VARCHAR(128) COLLATE utf8_bin NOT NULL DEFAULT '""' COMMENT '规则名称',
  `rule_details` TEXT COLLATE utf8_bin COMMENT '规则内容',
  `status` INT(11) NOT NULL DEFAULT '0' COMMENT '状态, 0:启用, 1:禁用, 2:删除',
  `created_user` VARCHAR(128) CHARACTER SET utf8mb4 COLLATE utf8mb4_bin NOT NULL DEFAULT '""' COMMENT '创建用户',
  `updated_user` VARCHAR(128) CHARACTER SET utf8mb4 COLLATE utf8mb4_bin NOT NULL DEFAULT '""' COMMENT '更新用户',
  `created_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '更新时间',
  `resp_id` INT(11) NOT NULL DEFAULT '0' COMMENT '响应id',
  `template_id` INT(11) DEFAULT '0' COMMENT '数据模版id tb_data_template关联id',
  PRIMARY KEY (`id`)
) ENGINE=INNODB AUTO_INCREMENT=606 DEFAULT CHARSET=utf8 COLLATE=utf8_bin COMMENT='规则表信息';
