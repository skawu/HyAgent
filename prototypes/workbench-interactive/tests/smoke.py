"""Independent UI smoke suite: run with python -m pip install playwright && playwright install chromium
Then python tests/smoke.py from the prototype directory.
No network requests, model calls or real engineering operations are performed.
"""
from pathlib import Path
from playwright.sync_api import sync_playwright

HTML = (Path(__file__).resolve().parents[1] / "index.html").read_text(encoding="utf-8")
cases = []

def verify(label, condition):
    if not condition:
        raise AssertionError(label)
    cases.append(label)

with sync_playwright() as playwright:
    browser = playwright.chromium.launch(headless=True)
    page = browser.new_page(viewport={"width": 1920, "height": 1080})
    errors = []
    page.on("pageerror", lambda err: errors.append(str(err)))
    # set_content deliberately avoids file:// navigation restrictions.
    page.set_content(HTML, wait_until="load")
    verify("initial-goal-view", page.locator("h1").inner_text() == "工作总览")
    page.keyboard.press("Control+k")
    verify("palette", page.get_by_role("dialog").count() == 1)
    page.locator("#command-query").fill("验证")
    page.locator('[data-command="nav:validation"]').click()
    verify("command-navigation", page.locator("h1").inner_text() == "证据中心")
    page.locator('[data-domain="work"]').click()
    page.locator("#new-goal").click()
    page.locator("#new-goal-title").fill("项目隔离的候选目标")
    page.locator('[data-modal-action="save-goal"]').click()
    verify("goal-draft-visible", page.get_by_text("项目隔离的候选目标").count() == 1)
    page.locator('[data-domain="engineering"]').click()
    editor = page.locator("#code-editor")
    editor.fill(editor.input_value() + "\n// draft\n")
    verify("unsaved-status", page.locator("#save-file").is_enabled())
    page.locator("#project-trigger").click()
    page.locator('[data-project-choice="sample"]').click()
    verify("unsaved-switch-warning", page.get_by_text("切换工程前需要处理草稿").count() == 1)
    page.locator('[data-modal-action="force-project"]').click()
    verify("project-switch", page.locator(".project-selector strong").inner_text() == "identity-service")
    verify("draft-isolation", page.get_by_text("项目隔离的候选目标").count() == 0)
    page.locator("#project-trigger").click()
    page.locator('[data-project-choice="hyagent"]').click()
    verify("draft-restored", page.get_by_text("项目隔离的候选目标").count() == 1)
    page.locator('[data-domain="engineering"]').click()
    verify("editor-restored", page.locator("#code-editor").input_value().endswith("// draft\n"))
    page.locator("#show-diff").click()
    page.locator("#open-threeway").click()
    verify("three-sources", page.get_by_text("三方修改比较").count() == 1)
    page.locator('[data-modal-action="simulate-external"]').click()
    page.locator('[data-view="editor"]').click()
    page.locator("#save-file").click()
    verify("external-change-blocked", page.get_by_text("三方修改比较").count() == 1)
    page.locator('[data-modal-action="clear-conflict"]').click()
    page.keyboard.press("Control+s")
    verify("save-demo-memory", page.locator("#save-file").is_disabled())
    page.locator('[data-domain="validation"]').click()
    page.locator('[data-view="acceptance"]').click()
    page.locator("#try-accept").click()
    verify("acceptance-blocked", page.get_by_text("正式验收不可操作").count() == 1)
    page.keyboard.press("Escape")
    page.locator("#focus").click()
    verify("focus-mode", page.locator(".side.hidden").count() == 1)
    verify("no-js-errors", not errors)
    browser.close()

print("PASS", len(cases), "offline prototype smoke assertions")
