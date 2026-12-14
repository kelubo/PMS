-- PMS 项目管理系统 · 建库脚本
-- 独立数据库 pms，不触碰 CMDB / Assets / IPMS / HRMS 的数据。
-- 从 CMDB projects 表整体拆出：26 个业务列原样继承，id 保留作跨系统关联键。

CREATE DATABASE IF NOT EXISTS `pms`
  DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci;
USE `pms`;

CREATE TABLE IF NOT EXISTS `projects` (
  `id`                            INT NOT NULL AUTO_INCREMENT COMMENT '原 CMDB projects.id，迁移时原样保留作关联键',
  `project_name`                  VARCHAR(255) DEFAULT NULL COMMENT '项目名称',
  `project_name_en`               VARCHAR(255) DEFAULT NULL COMMENT 'Project Name (English)',
  `repository_url`                VARCHAR(255) DEFAULT NULL COMMENT '版本库地址',
  `sub_project_name`              VARCHAR(255) DEFAULT NULL COMMENT '子项目名称',
  `sub_project_name_en`           VARCHAR(255) DEFAULT NULL COMMENT 'Sub Project Name (English)',
  `responsible_person`            VARCHAR(255) DEFAULT NULL COMMENT '负责人（自由文本，后续可收敛到 HRMS 工号）',
  `project_status`                VARCHAR(255) DEFAULT NULL COMMENT '项目状态',
  `test_environment_device_type`  VARCHAR(255) DEFAULT NULL COMMENT '测试环境设备类型',
  `test_environment_validity_date` DATE DEFAULT NULL COMMENT '测试环境有效期',
  `test_environment_ip_public`    VARCHAR(255) DEFAULT NULL COMMENT '测试环境IP（公网）',
  `test_environment_port_nat`     INT DEFAULT NULL COMMENT '测试环境Port（NAT）',
  `test_environment_ip_host`      VARCHAR(255) DEFAULT NULL COMMENT '测试环境IP（宿主机）',
  `test_environment_port_host`    INT DEFAULT NULL COMMENT '测试环境Port（宿主机）',
  `test_environment_ip_virtual`   VARCHAR(255) DEFAULT NULL COMMENT '测试环境IP（虚拟机）',
  `test_environment_port_virtual` INT DEFAULT NULL COMMENT '测试环境Port（虚拟机）',
  `test_environment_name_container` VARCHAR(255) DEFAULT NULL COMMENT '测试环境Name（容器）',
  `test_environment_port_container` INT DEFAULT NULL COMMENT '测试环境Port（容器）',
  `production_device_type`        VARCHAR(255) DEFAULT NULL COMMENT '正式环境设备类型',
  `production_validity_date`      DATE DEFAULT NULL COMMENT '正式环境有效期',
  `production_ip_public`          VARCHAR(255) DEFAULT NULL COMMENT '正式环境IP（公网）',
  `production_ip_host`            VARCHAR(255) DEFAULT NULL COMMENT '正式环境IP（宿主机）',
  `production_port_host`          INT DEFAULT NULL COMMENT '正式环境Port（宿主机）',
  `production_ip_virtual`         VARCHAR(255) DEFAULT NULL COMMENT '正式环境IP（虚拟机）',
  `production_port_virtual`       INT DEFAULT NULL COMMENT '正式环境Port（虚拟机）',
  `production_port_container`     INT DEFAULT NULL COMMENT '正式环境Port（容器）',
  `production_domain`             VARCHAR(255) DEFAULT NULL COMMENT '正式环境域名',
  `created_at`                    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT 'PMS 建档时间',
  `updated_at`                    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  PRIMARY KEY (`id`),
  KEY `idx_project_name` (`project_name`),
  KEY `idx_responsible_person` (`responsible_person`),
  KEY `idx_project_status` (`project_status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='项目档案（从 CMDB projects 拆出）';
