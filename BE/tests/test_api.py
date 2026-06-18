#!/usr/bin/env python3
"""EMS API integration tests."""

import json
import os
import subprocess
import sys
import time
import urllib.error
import urllib.request
from http.cookiejar import CookieJar

BASE = os.environ.get("EMS_BASE_URL", "http://127.0.0.1:8080")
CONFIG = os.environ.get("EMS_CONFIG", "config.test.yaml")


class Client:
    def __init__(self, base: str):
        self.base = base.rstrip("/")
        self.jar = CookieJar()
        self.opener = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(self.jar))

    def request(self, method: str, path: str, body=None):
        url = f"{self.base}{path}"
        data = None
        headers = {"Content-Type": "application/json"}
        if body is not None:
            data = json.dumps(body).encode("utf-8")
        # Windows loopback occasionally resets idle keep-alive connections;
        # retry transient resets so flakiness doesn't mask real failures.
        for attempt in range(3):
            req = urllib.request.Request(url, data=data, headers=headers, method=method)
            try:
                with self.opener.open(req, timeout=10) as resp:
                    raw = resp.read().decode("utf-8")
                    return resp.status, json.loads(raw) if raw else {}
            except urllib.error.HTTPError as e:
                raw = e.read().decode("utf-8")
                try:
                    return e.code, json.loads(raw)
                except json.JSONDecodeError:
                    return e.code, {"raw": raw}
            except (ConnectionResetError, urllib.error.URLError) as e:
                if attempt == 2:
                    raise
                time.sleep(0.3)

    def post(self, path: str, body=None):
        return self.request("POST", path, body)

    def get(self, path: str):
        return self.request("GET", path, None)


def assert_eq(label, got, expected):
    if got != expected:
        raise AssertionError(f"{label}: expected {expected!r}, got {got!r}")


def assert_true(label, cond):
    if not cond:
        raise AssertionError(label)


def wait_server(base: str, timeout=15):
    c = Client(base)
    deadline = time.time() + timeout
    while time.time() < deadline:
        try:
            _, body = c.post("/api/v1/auth/login", {"username": "admin", "password": "ems!123"})
            if body.get("code") == 0:
                return
        except Exception:
            pass
        time.sleep(0.3)
    raise RuntimeError("server not ready")


def start_server():
    proc = subprocess.Popen(
        ["go", "run", "./cmd/server", "-config", CONFIG],
        stdout=subprocess.PIPE,
        stderr=subprocess.STDOUT,
        text=True,
    )
    try:
        wait_server(BASE)
        return proc
    except Exception:
        proc.terminate()
        out, _ = proc.communicate(timeout=5)
        print(out)
        raise


def run_tests():
    c = Client(BASE)

    # login
    status, body = c.post("/api/v1/auth/login", {"username": "admin", "password": "ems!123"})
    assert_eq("login http", status, 200)
    assert_eq("login code", body["code"], 0)
    assert_eq("login role", body["data"]["role"], "admin")

    # create employee
    ts = int(time.time())
    emp_req = {
        "username": f"zhangsan_{ts}",
        "password": "InitialPassword123",
        "real_name": "张三",
        "mobile": f"138{ts % 100000000:08d}",
        "id_card": "440305199001011234",
        "bank_card": "6222020000000000000",
        "role": "employee",
        "department": "研发部",
        "position": "后端工程师",
        "onboarding_timestamp": ts,
        "probation_end_timestamp": ts + 86400 * 90,
        "contract_end_timestamp": ts + 86400 * 365 * 3,
    }
    _, body = c.post("/api/v1/employee/create", emp_req)
    assert_eq("create code", body["code"], 0)
    emp_id = body["data"]["employee_id"]

    # list employees
    _, body = c.post("/api/v1/employee/list", {"status": "active", "page": 1, "page_size": 20})
    assert_eq("list code", body["code"], 0)
    assert_true("list has employee", any(x["employee_id"] == emp_id for x in body["data"]["list"]))
    item = next(x for x in body["data"]["list"] if x["employee_id"] == emp_id)
    assert_eq("department", item.get("department"), "研发部")
    assert_true("id masked", "****" in item["id_card_masked"])

    # sensitive info
    _, body = c.post(
        "/api/v1/employee/get-sensitive-info",
        {"employee_id": emp_id, "secure_password": "ems!123"},
    )
    assert_eq("sensitive code", body["code"], 0)
    assert_eq("id card", body["data"]["id_card_clear"], "440305199001011234")

    # wrong secure password
    _, body = c.post(
        "/api/v1/employee/get-sensitive-info",
        {"employee_id": emp_id, "secure_password": "wrong"},
    )
    assert_eq("secure fail code", body["code"], 104)

    # contract warning (GET)
    _, body = c.get("/api/v1/employee/contract-warning-list")
    assert_eq("contract warn code", body["code"], 0)
    assert_true("contract warn is list", isinstance(body["data"], list))

    # payroll profile
    _, body = c.post(
        "/api/v1/payroll/profile/upsert",
        {
            "employee_id": emp_id,
            "base_salary": 15000.0,
            "bonus": 2000.0,
            "deduction_child_edu": 1000,
            "deduction_elderly_support": 2000,
            "housing_fund_base": 23620,
            "social_security_base": 23620,
        },
    )
    assert_eq("profile upsert code", body["code"], 0)

    _, body = c.post("/api/v1/payroll/profile/get", {"employee_id": emp_id})
    assert_eq("profile get code", body["code"], 0)
    assert_eq("base salary", body["data"]["base_salary"], 15000.0)

    # leave balance adjust
    _, body = c.post(
        "/api/v1/leave/balance/adjust",
        {"employee_id": emp_id, "leave_type": "annual", "balance_days": 5.0},
    )
    assert_eq("balance adjust code", body["code"], 0)

    _, body = c.post("/api/v1/leave/balance/get", {"employee_id": emp_id})
    assert_eq("balance get code", body["code"], 0)
    assert_true("has annual", any(b["leave_type"] == "annual" for b in body["data"]["balances"]))

    # login as employee
    ec = Client(BASE)
    _, body = ec.post("/api/v1/auth/login", {"username": emp_req["username"], "password": emp_req["password"]})
    assert_eq("emp login code", body["code"], 0)

    # employee apply leave (this one will be approved below)
    _, body = ec.post(
        "/api/v1/leave/apply",
        {
            "leave_type": "annual",
            "start_timestamp": ts,
            "end_timestamp": ts + 3600 * 4,
            "duration_days": 0.5,
            "reason": "个人事务",
        },
    )
    assert_eq("leave apply code", body["code"], 0)

    # ---- change & reset password ----
    # employee changes own password
    _, body = ec.post("/api/v1/auth/change-password", {
        "old_password": emp_req["password"],
        "new_password": "NewPass123",
    })
    assert_eq("change password code", body["code"], 0)
    # old password no longer works
    old_ec = Client(BASE)
    _, body = old_ec.post("/api/v1/auth/login", {"username": emp_req["username"], "password": emp_req["password"]})
    assert_eq("old password fails", body["code"], 106)
    # new password works
    new_ec = Client(BASE)
    _, body = new_ec.post("/api/v1/auth/login", {"username": emp_req["username"], "password": "NewPass123"})
    assert_eq("new password works", body["code"], 0)
    # weak new password rejected
    _, body = new_ec.post("/api/v1/auth/change-password", {
        "old_password": "NewPass123",
        "new_password": "123",
    })
    assert_eq("weak password rejected", body["code"], 106)
    # wrong old password rejected
    _, body = new_ec.post("/api/v1/auth/change-password", {
        "old_password": "WrongOld99",
        "new_password": "Another123",
    })
    assert_eq("wrong old password rejected", body["code"], 106)

    # admin resets the employee's password
    _, body = c.post("/api/v1/auth/reset-password", {
        "employee_id": emp_id,
        "new_password": "Reset1234",
    })
    assert_eq("reset password code", body["code"], 0)
    # employee can now log in with the reset password
    ec2 = Client(BASE)
    _, body = ec2.post("/api/v1/auth/login", {"username": emp_req["username"], "password": "Reset1234"})
    assert_eq("login after reset", body["code"], 0)

    # get leave record id via admin db not available - query by approving pending
    # use admin to review - we need leave_record_id; fetch from insufficient balance test path
    # Insert: admin lists via direct SQL not available. Approve with id=1 might work on fresh db.
    # Better: admin creates leave won't work. We'll query max id assumption from sequential inserts.
    # Use admin review with leave_record_id from a helper endpoint - none exists.
    # Workaround: first leave for this employee likely has predictable id; use binary search or
    # review id 1..N. For test DB, count leaves by applying and using last insert rowid via sqlite - skip.
    # Alternative: apply returns id - not in spec. Use admin to review leave_record_id=1 on fresh test db
    # after deleting old data. Test config uses separate db file - first leave id = 1.

    _, body = c.post("/api/v1/leave/review", {"leave_record_id": 1, "status": "approved"})
    if body["code"] != 0:
        # try finding by increment
        for lid in range(1, 20):
            _, body = c.post("/api/v1/leave/review", {"leave_record_id": lid, "status": "approved"})
            if body["code"] == 0:
                break
        else:
            raise AssertionError(f"leave review failed: {body}")
    assert_eq("leave review code", body["code"], 0)

    # balance deducted
    _, body = c.post("/api/v1/leave/balance/get", {"employee_id": emp_id})
    annual = next(b for b in body["data"]["balances"] if b["leave_type"] == "annual")
    assert_eq("balance after leave", annual["balance_days"], 4.5)

    # calculate payroll
    ym = time.strftime("%Y-%m")
    _, body = c.post(
        "/api/v1/payroll/calculate-sheet",
        {"year_month": ym, "config": {"ss_rate_personal": 0.103, "hf_rate_personal": 0.05}},
    )
    assert_eq("calc sheet code", body["code"], 0)
    assert_true("processed", body["data"]["processed_count"] >= 1)
    # CEO/admin has no payroll profile -> skipped, not aborting the batch
    assert_true("failed (ceo skipped)", body["data"]["failed_count"] >= 1)

    # employee payslip (secure_password = current password after reset)
    _, body = ec.post(
        "/api/v1/payroll/my-payslip",
        {"year_month": ym, "secure_password": "Reset1234"},
    )
    assert_eq("payslip code", body["code"], 0)
    assert_true("net salary positive", body["data"]["net_salary"] > 0)

    # payslip wrong password
    _, body = ec.post(
        "/api/v1/payroll/my-payslip",
        {"year_month": ym, "secure_password": "wrong"},
    )
    assert_eq("payslip fail code", body["code"], 104)

    # sheet list
    _, body = c.post("/api/v1/payroll/sheet/list", {"year_month": ym, "page": 1, "page_size": 20})
    assert_eq("sheet list code", body["code"], 0)
    assert_true("sheet list", body["data"]["total"] >= 1)

    # assets
    asset_no = f"EMS-MAC-{ts % 10000:04d}"
    _, body = c.post("/api/v1/asset/create", {"asset_no": asset_no, "model": "MacBook Pro M3"})
    assert_eq("asset create code", body["code"], 0)

    _, body = c.post(
        "/api/v1/asset/assign",
        {"asset_no": asset_no, "employee_id": emp_id, "assigned_at_timestamp": ts},
    )
    assert_eq("asset assign code", body["code"], 0)

    _, body = c.post("/api/v1/asset/return-confirm", {"asset_no": asset_no})
    assert_eq("asset return code", body["code"], 0)
    assert_true("return message", "回收" in body["message"])

    # forbidden: employee cannot create employee
    _, body = ec.post("/api/v1/employee/create", emp_req)
    assert_eq("forbidden code", body["code"], 105)

    # ---- new APIs (#18~#25) ----

    # #18 admin single employee detail (masked)
    _, body = c.post("/api/v1/employee/get", {"employee_id": emp_id})
    assert_eq("employee get code", body["code"], 0)
    assert_eq("employee get name", body["data"]["real_name"], "张三")
    assert_true("employee get id masked", "****" in body["data"]["id_card_masked"])
    assert_true("employee get bank masked", "****" in body["data"]["bank_card_masked"])

    # #18 nonexistent employee -> 106
    _, body = c.post("/api/v1/employee/get", {"employee_id": 999999})
    assert_eq("employee get notfound code", body["code"], 106)

    # #19 employee my-profile (no bank_card field)
    _, body = ec.get("/api/v1/employee/my-profile")
    assert_eq("my-profile code", body["code"], 0)
    assert_eq("my-profile name", body["data"]["real_name"], "张三")
    assert_true("my-profile no bank card", "bank_card_masked" not in body["data"])
    assert_true("my-profile id masked", "****" in body["data"]["id_card_masked"])

    # employee applying a NEW leave (pending, will not be reviewed)
    _, body = ec.post(
        "/api/v1/leave/apply",
        {
            "leave_type": "sick",
            "start_timestamp": ts + 3600 * 24,
            "end_timestamp": ts + 3600 * 28,
            "duration_days": 0.5,
            "reason": "感冒",
        },
    )
    assert_eq("leave apply2 code", body["code"], 0)

    # #20 employee my-records (filtered by pending)
    _, body = ec.get("/api/v1/leave/my-records?status=pending")
    assert_eq("my-records code", body["code"], 0)
    assert_true("my-records has pending", any(r["status"] == "pending" for r in body["data"]))

    # #20 my-records all
    _, body = ec.get("/api/v1/leave/my-records")
    assert_eq("my-records all code", body["code"], 0)
    assert_true("my-records all >=1", len(body["data"]) >= 1)

    # #21 admin pending-list
    _, body = c.get("/api/v1/leave/pending-list")
    assert_eq("pending-list code", body["code"], 0)
    assert_true("pending-list has pending", any(r["status"] == "pending" for r in body["data"]))
    pend = next(r for r in body["data"] if r["status"] == "pending")
    assert_true("pending-list has name", pend["real_name"] != "")
    pending_id = pend["leave_record_id"]

    # #21 employee cannot access pending-list -> 105
    _, body = ec.get("/api/v1/leave/pending-list")
    assert_eq("pending-list forbidden code", body["code"], 105)

    # #22 admin leave ledger (all, with filters)
    _, body = c.post("/api/v1/leave/list", {"status": "approved", "page": 1, "page_size": 20})
    assert_eq("leave list code", body["code"], 0)
    assert_true("leave list total >=1", body["data"]["total"] >= 1)
    assert_true("leave list approved", all(r["status"] == "approved" for r in body["data"]["list"]))

    _, body = c.post("/api/v1/leave/list", {"employee_id": emp_id, "page": 1, "page_size": 20})
    assert_eq("leave list by emp code", body["code"], 0)
    assert_true("leave list by emp all mine", all(r["employee_id"] == emp_id for r in body["data"]["list"]))

    # #23 admin payroll sheet detail
    _, body = c.post("/api/v1/payroll/sheet/detail", {"employee_id": emp_id, "year_month": ym})
    assert_eq("sheet detail code", body["code"], 0)
    assert_true("sheet detail net", body["data"]["net_salary"] > 0)
    assert_eq("sheet detail name", body["data"]["real_name"], "张三")
    # annual leave is paid -> not deducted; only sick leave (none approved) deducts
    assert_eq("sheet detail no annual deduct", body["data"]["leave_deduction"], 0.0)

    # #23 nonexistent month -> 103
    _, body = c.post("/api/v1/payroll/sheet/detail", {"employee_id": emp_id, "year_month": "2020-01"})
    assert_eq("sheet detail notfound code", body["code"], 103)

    # new asset assigned to employee (kept assigned for my-list)
    asset_no2 = f"EMS-DIS-{ts % 10000:04d}"
    _, body = c.post("/api/v1/asset/create", {"asset_no": asset_no2, "model": "Dell U2723QE"})
    assert_eq("asset create2 code", body["code"], 0)
    _, body = c.post(
        "/api/v1/asset/assign",
        {"asset_no": asset_no2, "employee_id": emp_id, "assigned_at_timestamp": ts},
    )
    assert_eq("asset assign2 code", body["code"], 0)

    # #24 admin asset list (filter by employee)
    _, body = c.post("/api/v1/asset/list", {"employee_id": emp_id, "page": 1, "page_size": 20})
    assert_eq("asset list code", body["code"], 0)
    assert_true("asset list has asset", any(a["asset_no"] == asset_no2 for a in body["data"]["list"]))
    a2 = next(a for a in body["data"]["list"] if a["asset_no"] == asset_no2)
    assert_eq("asset list name", a2["real_name"], "张三")

    # #24 asset list filter by status
    _, body = c.post("/api/v1/asset/list", {"status": "idle", "page": 1, "page_size": 20})
    assert_eq("asset list idle code", body["code"], 0)
    assert_true("asset list idle all idle", all(a["status"] == "idle" for a in body["data"]["list"]))

    # #25 employee my-list
    _, body = ec.get("/api/v1/asset/my-list")
    assert_eq("asset my-list code", body["code"], 0)
    assert_true("asset my-list has asset", any(a["asset_no"] == asset_no2 for a in body["data"]))

    print("ALL TESTS PASSED")


def main():
    proc = None
    if os.environ.get("EMS_SKIP_START") != "1":
        proc = start_server()
    try:
        run_tests()
    finally:
        if proc:
            proc.terminate()
            proc.wait(timeout=5)


if __name__ == "__main__":
    try:
        main()
    except Exception as e:
        print(f"FAILED: {e}", file=sys.stderr)
        sys.exit(1)
