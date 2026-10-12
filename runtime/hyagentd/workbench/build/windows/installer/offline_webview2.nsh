# Offline WebView2 deployment for the HyAgent Workbench installer (P0A-08 R3-C).
#
# The Wails NSIS template installs WebView2 by bundling MicrosoftEdgeWebview2Setup.exe - the *bootstrapper*,
# about 1.8 MB - and running it with /silent /install. That bootstrapper downloads the runtime from the internet
# while installing, so the produced installer is an online installer: on a machine without WebView2 and without a
# network it cannot complete.
#
# This macro bundles Microsoft's **Evergreen Standalone installer** instead (~204 MB, signed by Microsoft) and runs
# it with the same switches, so the runtime is installed from the package itself with no network access.
#
# It lives in project.nsi's own template directory and is included from project.nsi, which is user-editable source.
# wails_tools.nsh is deliberately NOT edited: `wails build` regenerates it ("DO NOT EDIT - Generated automatically
# by `wails build`"), which would silently bring the online bootstrapper back.
#
# The payload is fetched and verified by fetch_webview2_offline.ps1 and is not committed (204 MB).

!include "LogicLib.nsh"

!ifndef HYAGENT_WEBVIEW2_PAYLOAD
    !define HYAGENT_WEBVIEW2_PAYLOAD "webview2\MicrosoftEdgeWebView2RuntimeInstallerX64.exe"
!endif

!macro hyagent.webview2offline
    !ifndef WAILS_INSTALL_WEBVIEW_DETAILPRINT
        !define WAILS_INSTALL_WEBVIEW_DETAILPRINT "Installing: WebView2 Runtime (offline package)"
    !endif

    SetRegView 64
    # The same detection the Wails macro uses: a non-empty pv on the per-machine key means the runtime is present.
    ReadRegStr $0 HKLM "SOFTWARE\WOW6432Node\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}" "pv"
    ${If} $0 != ""
        DetailPrint "WebView2 Runtime already present ($0); the bundled offline installer is not needed."
        Goto hyagent_webview2_done
    ${EndIf}

    ${If} ${REQUEST_EXECUTION_LEVEL} == "user"
        ReadRegStr $0 HKCU "Software\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}" "pv"
        ${If} $0 != ""
            DetailPrint "WebView2 Runtime already present for this user ($0); the bundled offline installer is not needed."
            Goto hyagent_webview2_done
        ${EndIf}
    ${EndIf}

    # No runtime found: install it from the package. This is the only path that touches the machine's WebView2, and
    # it uses no network, which is the whole point of this macro.
    SetDetailsPrint both
    DetailPrint "${WAILS_INSTALL_WEBVIEW_DETAILPRINT}"
    SetDetailsPrint listonly

    InitPluginsDir
    CreateDirectory "$pluginsdir\hyagentwebview2"
    SetOutPath "$pluginsdir\hyagentwebview2"
    File "${HYAGENT_WEBVIEW2_PAYLOAD}"
    ExecWait '"$pluginsdir\hyagentwebview2\MicrosoftEdgeWebView2RuntimeInstallerX64.exe" /silent /install' $1
    ${If} $1 != 0
        DetailPrint "The bundled offline WebView2 installer exited with $1."
    ${EndIf}

    SetDetailsPrint both
    hyagent_webview2_done:
!macroend
