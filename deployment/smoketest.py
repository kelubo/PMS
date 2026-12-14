#!/usr/bin/env python3
"""PMS 真机冒烟测试：全部走 HTTP API，不直连数据库。

用法：
    PMS_PASSWORD='你的口令' python3 smoketest.py --base-url http://192.168.4.19/pms/api/v1

测试数据用 TEST- 前缀，测完用 api DELETE 清理（PMS 项目允许删除）。
"""

import argparse
import getpass
import json
import os
import sys
import time
import urllib.error
import urllib.request


class Client:
    def __init__(self, base_url):
        self.base = base_url.rstrip('/')
        self.token = ''

    def request(self, method, path, body=None):
        data = json.dumps(body, ensure_ascii=False).encode('utf-8') if body is not None else None
        headers = {'Content-Type': 'application/json'}
        if self.token:
            headers['Authorization'] = 'Bearer ' + self.token
        req = urllib.request.Request(self.base + path, data=data, headers=headers, method=method)
        try:
            with urllib.request.urlopen(req, timeout=15) as resp:
                raw = resp.read().decode('utf-8')
                return resp.status, (json.loads(raw) if raw else {})
        except urllib.error.HTTPError as e:
            raw = e.read().decode('utf-8', 'replace')
            try:
                return e.code, json.loads(raw)
            except Exception:
                return e.code, {'error': raw}

    def get(self, path):
        return self.request('GET', path)

    def post(self, path, body=None):
        return self.request('POST', path, body if body is not None else {})

    def put(self, path, body=None):
        return self.request('PUT', path, body if body is not None else {})

    def delete(self, path):
        return self.request('DELETE', path)


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument('--base-url', default='http://127.0.0.1/pms/api/v1')
    ap.add_argument('--username', default='admin')
    ap.add_argument('--password', default=os.environ.get('PMS_PASSWORD', ''))
    args = ap.parse_args()
    password = args.password or getpass.getpass('PMS 口令：')

    c = Client(args.base_url)
    checks = []

    def check(name, cond, extra=''):
        checks.append((name, bool(cond)))
        print(('[PASS] ' if cond else '[FAIL] ') + name + ((' ' + str(extra)) if not cond else ''))

    status, health = c.get('/health')
    check('健康检查', status == 200 and health.get('status') == 'ok', health)
    if status != 200:
        return 1

    status, auth = c.get('/auth/status')
    if auth.get('enabled'):
        status, login = c.post('/auth/login', {'username': args.username, 'password': password})
        ok = status == 200 and bool(login.get('token'))
        check('登录取得令牌', ok, login)
        if ok:
            c.token = login['token']
        else:
            return 1

    status, fields = c.get('/fields')
    check('字段定义接口', status == 200 and len(fields) == 26, f'{len(fields) if isinstance(fields, list) else fields} 列')

    status, dashboard = c.get('/dashboard')
    check('概览统计', status == 200 and 'total' in dashboard, dashboard)

    name = 'TEST-' + time.strftime('%Y%m%d%H%M%S')
    payload = {
        'projectName': name, 'projectNameEn': 'Smoke Test',
        'responsiblePerson': '冒烟测试', 'projectStatus': '测试中',
        'repositoryUrl': 'https://example.invalid/test.git',
        'testEnvironmentIpHost': '192.0.2.10', 'testEnvironmentPortHost': 8080,
        'productionDomain': 'test.example.invalid',
    }
    status, created = c.post('/projects', payload)
    pid = created.get('id') if isinstance(created, dict) else None
    check('新建项目', status == 200 and bool(pid), created)

    if pid:
        status, got = c.get(f'/projects/{pid}')
        check('按 ID 查询', status == 200 and got.get('projectName') == name, got)
        status, _ = c.put(f'/projects/{pid}', {'projectStatus': '已完成'})
        check('修改项目', status == 200, _)
        from urllib.parse import quote
        status, listed = c.get('/projects?q=' + quote(name))
        check('按关键字搜索', status == 200 and listed.get('total', 0) >= 1, listed)
        status, _ = c.delete(f'/projects/{pid}')
        check('清理测试数据', status == 200, _)

    failed = [n for n, ok in checks if not ok]
    print(f'\n结果：{len(checks) - len(failed)} 通过，{len(failed)} 失败')
    if failed:
        print('失败项：' + '、'.join(failed))
        return 1
    return 0


if __name__ == '__main__':
    sys.exit(main())
