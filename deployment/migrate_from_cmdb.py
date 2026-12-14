#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""CMDB → PMS 项目档案离线迁移脚本。

定位：一次性离线运维动作，跑完即结束；不是两个系统之间的运行时接口。
      运行时两系统各自独立，绝不互连对方数据库。

数据源：cmdb.projects（26 个业务列）
目标：  pms.projects（同 26 列，外加 created_at/updated_at 由数据库生成）

关键规则：
  1. 全量继承：26 列原样复制，不裁剪、不转换。
  2. ID 原样保留：cmdb.projects.id 是外部引用键，重编会断链。
  3. 幂等：INSERT IGNORE（按主键），重复执行不覆盖 PMS 里已产生的新修改。
  4. 清列另做：本脚本只写 PMS，从不清 CMDB。清列在 PMS 稳定后单独执行
     deployment/clear_cmdb_projects.sql。

依赖：pip3 install pymysql

用法：
  python3 migrate_from_cmdb.py --self-test
  python3 migrate_from_cmdb.py --cmdb-dsn 'user:pw@tcp(host:3306)/cmdb' \
      --pms-dsn 'user:pw@tcp(host:3306)/pms'            # 只读预览（默认）
  python3 migrate_from_cmdb.py --cmdb-dsn ... --pms-dsn ... --apply  # 实际写入
"""

import argparse
import re
import sys

try:
    import pymysql
    import pymysql.cursors
except ImportError:
    pymysql = None


DSN_RE = re.compile(
    r"^(?P<user>[^:]+):(?P<pw>[^@]*)@tcp\((?P<host>[^:]+):(?P<port>\d+)\)/(?P<db>.+)$"
)

# 与 PMS init.sql / Go store.Columns 完全一致的 26 列，顺序须一致。
COLUMNS = [
    "id",
    "project_name", "project_name_en", "repository_url",
    "sub_project_name", "sub_project_name_en", "responsible_person", "project_status",
    "test_environment_device_type", "test_environment_validity_date",
    "test_environment_ip_public", "test_environment_port_nat",
    "test_environment_ip_host", "test_environment_port_host",
    "test_environment_ip_virtual", "test_environment_port_virtual",
    "test_environment_name_container", "test_environment_port_container",
    "production_device_type", "production_validity_date",
    "production_ip_public", "production_ip_host", "production_port_host",
    "production_ip_virtual", "production_port_virtual",
    "production_port_container", "production_domain",
]


def parse_dsn(dsn):
    m = DSN_RE.match(dsn or "")
    if not m:
        raise ValueError(f"DSN 格式错误：{dsn!r}，应为 user:pw@tcp(host:port)/db")
    return {
        "user": m.group("user"), "password": m.group("pw"),
        "host": m.group("host"), "port": int(m.group("port")),
        "database": m.group("db"), "charset": "utf8mb4",
        "cursorclass": pymysql.cursors.DictCursor,
    }


def connect(dsn):
    if pymysql is None:
        raise RuntimeError("缺少 pymysql，请先执行：pip3 install pymysql")
    return pymysql.connect(**parse_dsn(dsn))


def self_test():
    """不连库，验证列定义、SQL 构造与样例映射逻辑。"""
    assert len(COLUMNS) == 27, f"应有 27 列（id + 26 业务列），实际 {len(COLUMNS)}"
    assert COLUMNS[0] == "id", "第一列必须是 id"
    assert len(set(COLUMNS)) == len(COLUMNS), "列名不能重复"
    required = ["project_name", "responsible_person", "project_status",
                "test_environment_ip_host", "production_domain"]
    for c in required:
        assert c in COLUMNS, f"缺少关键列 {c}"
    collist = ",".join(f"`{c}`" for c in COLUMNS)
    placeholders = ",".join(["%s"] * len(COLUMNS))
    assert collist.count("`") == len(COLUMNS) * 2
    assert placeholders.count("%s") == len(COLUMNS)
    sample = {"id": 1, "project_name": "示例项目", "responsible_person": "张三"}
    vals = tuple(sample.get(c) for c in COLUMNS)
    assert len(vals) == len(COLUMNS) and vals[1] == "示例项目"
    print("[self-test] 通过：27 列定义、SQL 占位符、ID 保留与样例映射均正确")


def fetch_source(cmdb):
    collist = ",".join(f"`{c}`" for c in COLUMNS)
    with cmdb.cursor() as cur:
        cur.execute(f"SELECT {collist} FROM `projects` ORDER BY id")
        return cur.fetchall()


def preview(rows):
    print(f"cmdb.projects 共 {len(rows)} 条，将全部迁入 pms.projects（ID 原样保留）")
    for r in rows[:5]:
        print(f"  id={r['id']} {str(r['project_name'])!r} "
              f"负责人={str(r['responsible_person'])!r} 状态={str(r['project_status'])!r}")
    if len(rows) > 5:
        print(f"  ... 其余 {len(rows) - 5} 条省略")


def apply(pms, rows):
    """写入 PMS。表级事务：全部成功或全部回滚。"""
    collist = ",".join(f"`{c}`" for c in COLUMNS)
    placeholders = ",".join(["%s"] * len(COLUMNS))
    sql = f"INSERT IGNORE INTO `projects` ({collist}) VALUES ({placeholders})"
    try:
        with pms.cursor() as cur:
            for row in rows:
                cur.execute(sql, tuple(row[c] for c in COLUMNS))
        pms.commit()
        print(f"迁移完成：pms.projects 写入 {len(rows)} 条（已存在 ID 被忽略，不覆盖）")
    except Exception:
        pms.rollback()
        raise


def main():
    ap = argparse.ArgumentParser(description="CMDB → PMS 项目档案离线迁移")
    ap.add_argument("--cmdb-dsn", help="user:pw@tcp(host:3306)/cmdb")
    ap.add_argument("--pms-dsn", help="user:pw@tcp(host:3306)/pms")
    ap.add_argument("--self-test", action="store_true", help="本地自检，不连库")
    ap.add_argument("--apply", action="store_true", help="实际写入（默认只读预览）")
    args = ap.parse_args()

    if args.self_test:
        self_test()
        return
    if not args.cmdb_dsn or not args.pms_dsn:
        ap.error("需要 --cmdb-dsn 与 --pms-dsn（或用 --self-test）")

    cmdb = connect(args.cmdb_dsn)
    pms = None
    try:
        rows = fetch_source(cmdb)
        if args.apply:
            pms = connect(args.pms_dsn)
            apply(pms, rows)
        else:
            print("=== 迁移预览（只读，未写入任何数据）===")
            preview(rows)
            print("\n确认无误后加 --apply 执行写入")
    finally:
        cmdb.close()
        if pms:
            pms.close()


if __name__ == "__main__":
    main()
