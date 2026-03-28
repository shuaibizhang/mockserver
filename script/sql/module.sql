USE mockserver;

DROP TABLE IF EXISTS `module`;

CREATE TABLE `module` (
  `id` BIGINT(20) UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '自增id',
  `name` VARCHAR(64) COLLATE utf8mb4_bin NOT NULL DEFAULT '""' COMMENT '模块名',
  `disf_name` VARCHAR(128) COLLATE utf8mb4_bin NOT NULL DEFAULT '""' COMMENT 'disf名称',
  `service_name` VARCHAR(128) COLLATE utf8mb4_bin NOT NULL DEFAULT '""' COMMENT '服务名称usn,服务唯一标识',
  `chibi_id` VARCHAR(64) COLLATE utf8mb4_bin NOT NULL DEFAULT '0' COMMENT '赤壁ID',
  `protocol` INT(11) NOT NULL DEFAULT '0' COMMENT '协议类型, 1:http，2:thrift',
  `status` INT(11) NOT NULL DEFAULT '0' COMMENT '状态, 0:启用, 1:禁用, 2:删除',
  `created_user` VARCHAR(128) COLLATE utf8mb4_bin NOT NULL DEFAULT '""' COMMENT '创建用户',
  `updated_user` VARCHAR(128) COLLATE utf8mb4_bin NOT NULL DEFAULT '""' COMMENT '更新用户',
  `created_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  `updated_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '更新时间',
  `odin_name` VARCHAR(128) COLLATE utf8mb4_bin NOT NULL DEFAULT '',
  `description` TEXT COLLATE utf8mb4_bin,
  `port` INT(11) NOT NULL,
  `thrift_version` VARCHAR(11) COLLATE utf8mb4_bin DEFAULT '""',
  `thrift_protocol` INT(11) NOT NULL DEFAULT '0' COMMENT 'protocol协议，0:binary, 1:compact, 2:json, 3:simplejson',
  `thrift_transport` VARCHAR(256) COLLATE utf8mb4_bin NOT NULL DEFAULT '["framed"]' COMMENT 'Thrift传输方式，可选framed buffered',
  `includeChibiIds` JSON DEFAULT NULL,
  `include_chibiIds` JSON DEFAULT NULL,
  `is_include` INT(11) DEFAULT '0',
  `include_thriftname` JSON DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=INNODB AUTO_INCREMENT=570 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='模块表';
