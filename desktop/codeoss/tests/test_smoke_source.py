"""Static fail-closed surface checks; no Windows execution claim."""
from pathlib import Path
import unittest

SCRIPT=Path(__file__).resolve().parents[1]/'smoke_windows.ps1'

class WindowsSmokeSource(unittest.TestCase):
    def test_smoke_requires_disposable_vm_and_installer(self):
        s=SCRIPT.read_text(encoding='utf-8')
        for term in ('HYAGENT_EPHEMERAL_WINDOWS_VM','I_AM_A_DISPOSABLE_VM',
                     "'.exe'",'1048576','Inno install failed','Uninstall failed'):
            self.assertIn(term,s)
        self.assertNotIn('vsce package',s)
        self.assertNotIn('gh release create',s)

    def test_install_requires_real_executable_and_internal_workbench(self):
        s=SCRIPT.read_text(encoding='utf-8')
        for term in ('HyAgent.exe','hyagent-workbench/package.json',
                     'hyagent-workbench/media/index.html', 'executable_launch_pass',
                     'uninstall_pass'):
            self.assertIn(term,s)

    def test_smoke_cannot_grant_release_or_rust_acceptance(self):
        s=SCRIPT.read_text(encoding='utf-8')
        for term in ('rust_core_machine_accepted = $false',
                     'user_goal_e2e_accepted = $false',
                     'authorized_for_release = $false'):
            self.assertIn(term,s)
        self.assertIn('INSTALL_LAUNCH_UNINSTALL_PASS_PENDING_PRODUCT_E2E',s)

if __name__=='__main__':unittest.main()
