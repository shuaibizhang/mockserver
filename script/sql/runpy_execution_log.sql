USE mockserver;

DROP TABLE IF EXISTS `runpy_execution_log`;

CREATE TABLE `runpy_execution_log` (
  `id` BIGINT(20) UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '自增id',
  `execution_id` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '唯一的执行ID',
  `script_md5` VARCHAR(64) NOT NULL DEFAULT '' COMMENT '执行脚本的md5值',
  `req_data` LONGTEXT COLLATE utf8_bin COMMENT '脚本请求参数 (包含 request 和 extra_params)',
  `resp_template` LONGTEXT COLLATE utf8_bin COMMENT '脚本响应参数，对应配置的数据模板',
  `created_time` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_execution_id` (`execution_id`)
) ENGINE=INNODB DEFAULT CHARSET=utf8 COLLATE=utf8_bin COMMENT='runpy脚本执行日志表';
