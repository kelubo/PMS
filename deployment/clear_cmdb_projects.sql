-- ============================================================
-- CMDB projects 清列脚本（清列不删行）
-- 只在 PMS 正式启用并稳定运行后执行！不要在迁移当天执行。
-- 本脚本为产物，未经运维手工确认不会在任何库上执行。
-- ============================================================

-- 第一步：备份（在 MySQL 客户端外执行，或手工导出）
-- mysqldump -h 192.168.4.100 -u <user> -p cmdb projects > cmdb-projects-backup-before-clear.sql

USE cmdb;

-- 执行前核对：确认行数与项目名（应当非空）
SELECT COUNT(*) AS total_rows,
       COUNT(project_name) AS named_rows
FROM projects;

START TRANSACTION;

-- 第二步：26 个业务列全部置 NULL，id 保留作与 PMS 的关联键
UPDATE projects SET
  project_name = NULL,
  project_name_en = NULL,
  repository_url = NULL,
  sub_project_name = NULL,
  sub_project_name_en = NULL,
  responsible_person = NULL,
  project_status = NULL,
  test_environment_device_type = NULL,
  test_environment_validity_date = NULL,
  test_environment_ip_public = NULL,
  test_environment_port_nat = NULL,
  test_environment_ip_host = NULL,
  test_environment_port_host = NULL,
  test_environment_ip_virtual = NULL,
  test_environment_port_virtual = NULL,
  test_environment_name_container = NULL,
  test_environment_port_container = NULL,
  production_device_type = NULL,
  production_validity_date = NULL,
  production_ip_public = NULL,
  production_ip_host = NULL,
  production_port_host = NULL,
  production_ip_virtual = NULL,
  production_port_virtual = NULL,
  production_port_container = NULL,
  production_domain = NULL;

-- 第三步：核对——行数不变、业务列全空、id 仍在
SELECT COUNT(*) AS rows_after,
       COUNT(project_name) AS named_after,
       COUNT(id) AS ids_after
FROM projects;

-- 确认无误后再提交；有问题执行 ROLLBACK;
COMMIT;
