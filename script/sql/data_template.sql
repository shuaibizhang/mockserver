USE mockserver;

DROP TABLE IF EXISTS `data_template`;

CREATE TABLE `data_template` (
  `id` BIGINT(20) UNSIGNED NOT NULL AUTO_INCREMENT,
  `name` VARCHAR(128) COLLATE utf8_bin NOT NULL DEFAULT '' COMMENT '数据模版名称',
  `interface_id` INT(11) NOT NULL DEFAULT '0' COMMENT 'tb_interface的接口id',
  `data` LONGTEXT COLLATE utf8_bin COMMENT '数据内容',
  `creator` VARCHAR(128) CHARACTER SET utf8mb4 COLLATE utf8mb4_bin NOT NULL DEFAULT '""' COMMENT '创建人',
  `current_operator` VARCHAR(128) CHARACTER SET utf8mb4 COLLATE utf8mb4_bin NOT NULL DEFAULT '""' COMMENT '最近更新人',
  `create_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `update_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '更新时间',
  `status` INT(11) DEFAULT '0' COMMENT '软删除标记',
  `description` TEXT COLLATE utf8_bin COMMENT '描述',
  PRIMARY KEY (`id`)
) ENGINE=INNODB AUTO_INCREMENT=94 DEFAULT CHARSET=utf8 COLLATE=utf8_bin COMMENT='数据模板表';