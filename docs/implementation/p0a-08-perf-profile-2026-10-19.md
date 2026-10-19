# P0A-08 性能分解测量 — 2026-10-19

> Status: **EVIDENCE / NOT ENGINEERING ACCEPTANCE / NOT A BUDGET CHANGE**
> Scope: #91 P0A-08, PR #137 (`4bea7d1`) + PR #142 (`c62d518`)
> Trigger: `HYDEC-20261019-001` 判 `PERF FAIL` 后，Owner 需要先回答「583.6 MB 由谁占有」，再决定返工方向。

## 1. 方法与口径

| 项 | 值 |
|---|---|
| 机器 | Windows 11 26200 / i7-13700K（16C/24T）/ 31.7 GB（**非 4C/8GB 参考机**） |
| 构建 | `wails build`（Wails v2.16.0，Go 1.27.1），产物 `HyAgent Workbench.exe` |
| 采样 | `Get-Process` 的 `WorkingSet64`（WS）与 `PrivateMemorySize64`（Private），每 5 s 一次 |
| 进程归属 | 从宿主 PID 沿 `ParentProcessId` 递归构树；不统计机器上其他应用的 `msedgewebview2` |
| 运行态 | 仅测「选择工作区」初始界面（未连接 workspace、未启动 `hyagentd`） |
| Runtime 单独测量 | `hyagentd.exe --workspace <tmp> --port 0` 空闲 40 s |

WS 会把共享页重复计入每个进程，Private 不重复；两者不可互相换算。这一点是本次测量最重要的发现之一。

## 2. 结果 A — Workbench 初始界面（20 s 预热 + 12×5 s）

| 进程 | 平均 WS (MB) | 平均 Private (MB) |
|---|---:|---:|
| `HyAgent Workbench`（宿主） | 31.0 | 51.8 |
| `msedgewebview2` #1（browser） | 163.8 | 68.5 |
| `msedgewebview2` #2 | 75.9 | 28.0 |
| `msedgewebview2` #3 | 54.3 | 17.1 |
| `msedgewebview2` #4 | 37.1 | 11.6 |
| `msedgewebview2` #5 | 27.7 | 16.3 |
| `msedgewebview2` #6 | 20.0 | 7.6 |
| `msedgewebview2` #7 | 15.4 | 3.2 |
| **合计（8 进程）** | **425.2** | **204.1** |
| 其中 WebView2 小计 | 394.2 | 152.3 |

### 2.1 按 WebView2 进程类型分解（单次快照）

| 进程 | 类型 | WS (MB) | Private (MB) |
|---|---|---:|---:|
| `msedgewebview2`（browser） | — | 159.5 | 68.3 |
| `msedgewebview2` | `renderer` | 73.5 | 27.7 |
| `msedgewebview2` | `gpu-process` | 51.4 | 17.3 |
| `msedgewebview2` | `utility` / NetworkService | 36.4 | 11.6 |
| `msedgewebview2` | `utility` / ProxyResolverFactory | 25.0 | 13.7 |
| `msedgewebview2` | `utility` / StorageService | 20.0 | 7.6 |
| `msedgewebview2` | `crashpad-handler` | 18.7 | 3.4 |
| `HyAgent Workbench`（宿主） | — | 31.3 | 52.4 |
| **合计** | 8 进程 | **415.8** | **202.0** |

三点观察：

- **GPU 进程仍存在（51.4 MB）**，即使 `WebviewGpuIsDisabled: true` 已生效。该选项关闭硬件加速，但不会消除 `gpu-process`；要进一步削减必须改 WebView2 启动参数，而 Wails v2.16 的 `windows.Options` 不提供追加参数入口。
- **Chromium 固定开销约 333 MB WS**（browser + renderer + network + storage + proxy + crashpad，不含 GPU）。这不是本项目的代码占用，而是嵌入式浏览器的进程模型成本。
- 与 12 次均值（425.2 / 204.1）相差 <3 %，说明单次快照足以代表稳定态。

## 3. 结果 B — `hyagentd` 单独空闲

| 指标 | 值 |
|---|---:|
| 平均 WS | 67.8 MB |
| 平均 Private | 47.8 MB |
| 采样次数 | 8 |

Runtime 是被测组件中最轻的一个。

### 3.1 CPU 基线（初始界面，10 s 间隔）

计划 30 次采样（5 分钟），实际应用在约 110 s 时自行退出，得到 11 个有效区间：

| 进程 | 平均 CPU（单核 %） | WS (MB) | Private (MB) |
|---|---:|---:|---:|
| `msedgewebview2`（browser） | **1.016** | 165.7 | 67.8 |
| `msedgewebview2`（renderer） | 0.069 | 75.8 | 30.2 |
| 其余 WebView2 子进程 | ≤0.035 | 148.9 | 52.7 |
| `HyAgent Workbench`（宿主） | 0.000 | 31.1 | 51.9 |
| **合计** | **1.136** | **421.5** | **202.6** |

**这是「未连接」状态，没有任何 5 s 轮询**，全部 CPU 由 WebView2 自身产生。也就是说 `<1 %` 的预算在应用开始做任何事之前就被浏览器进程单独占满（1.016 %）。

## 4. 组合下限（未连接态相加，非连接态实测）

| 组成 | WS (MB) | Private (MB) |
|---|---:|---:|
| Workbench 宿主 | 31.0 | 51.8 |
| WebView2（7 进程） | 394.2 | 152.3 |
| `hyagentd` | 67.8 | 47.8 |
| **合计** | **493.0** | **251.9** |

历史连接态记录为 **583.6 MB**（`HYDEC-20261019-001` 引用值）。它与「WS 合计 493 + 连接后 WebView2 增长 **90.6**」吻合；与 Private 口径（下界 252）不相符。因此该历史数字**最可能是 WS 合计**，但原始记录未标注口径。

## 5. 结论

1. **WebView2 是绝对主项**：仅初始界面就占 394.2 MB WS，是 512 MB 预算的 **77 %**，而宿主机只占 31.0 MB。按进程类型看，Chromium 固定开销（browser + renderer + network + storage + proxy + crashpad）约 **333 MB**，其中 browser 进程单独 159.5 MB。
2. **Runtime 不是问题**：`hyagentd` 空闲 67.8 MB WS / 47.8 MB Private；把它优化到 0 也无法弥补 WebView2 的占用。
3. **口径决定结论**：
   - 若门槛按 **WS** 计：静态下限 493 MB，只剩 19 MB 余量，而连接态实测增长约 **90.6 MB** → 超出约 **71.6 MB**，`PERF FAIL` 成立且无法靠调 Runtime 解决。
   - 若门槛按 **Private** 计：静态下限 251.9 MB，余量约 260 MB；连接态是否达标可用一次真实测量直接判定。
4. **验收定义存在事实缺口**：`desktop-install-runtime-resource-budget-v1` 要求同时记录 WS、Private 与共享页处理方式，但未指明哪一个是 512 MB 的门禁口径，历史证据也没有标注。**这不是撤回 `PERF FAIL`，也不是要求上调预算**；它说明当前返工没有可判定的目标。
5. **CPU 预算同样在基线之下**：未连接、无轮询时合计 1.136 % 单核，其中 browser 进程单独 1.016 %。`<1 %` 的预算被浏览器进程占满，应用代码的轮询/渲染优化无法把它拉回阈值内。
6. **设计目标与当前栈冲突**：内存（按 WS）与 CPU 两项都低于嵌入式 Chromium 的静态基线。这不是实现缺陷，而是「独立桌面工作台」这一形态与「<=512 MB / <1 %」这组目标在当前客户端技术组合下的结构性矛盾。

## 6. 返工建议（Owner，未执行）

- 不先做投机性优化。栈内微优化（连接复用、轮询改订阅、关闭 GPU）最多影响几十 MB 与不到 1 % CPU，无法跨越基线；先把方向定在设计层。
- 若保留「独立桌面工作台」形态并坚持两项预算，客户端必须移出嵌入式 Chromium（原生 UI 或外部浏览器承载）。这属于技术选型变更（`AUTHORITY_CHANGE`），需 Human 决策。
- 若保留当前栈，则必须重新定义可接受的非功能目标（例如按 Private Bytes 计量、CPU 目标分档）。这属于 `ACCEPTANCE_CHANGE`，需 Human 决策。
- 无论哪条，先固定门禁口径：本次不改变 512 MB 阈值，只确认用哪个计量。
- 口径定为 **WS** → 返工候选只剩两类：减少 WebView2 进程模型（可行性需实测，可能仍不可达）或移出嵌入式 Chromium（`AUTHORITY_CHANGE`，需新的技术决策）。
- 口径定为 **Private** → 立即补一次真实连接态测量即可判定；无需先改代码。
- 进程模型的量化上界：即使设法去掉 `gpu-process`（51.4）与 `proxy_resolver`（25.0），静态也仅降到 416.6 MB，加连接态增长 90.6 后约 **507 MB**——贴着阈值，且需改动浏览器渲染与代理行为，属于技术决策，不能当作可靠达标路径。
- 无论哪种口径，4C/8GB 参考机与 8 h 曲线仍需单独窗口，不能用本机 16C/24T 代替。

## 7. 可复现命令

```powershell
# 构建（Wails v2.16.0）——就地切换分支，不建 worktree
$env:PATH='C:\Users\maoxu\sdk\bin;C:\Qt\Tools\mingw1310_64\bin;C:\Users\maoxu\sdk\go1.27.1\go\bin;'+$env:PATH
$env:GOPROXY='https://goproxy.cn,direct'; $env:GOSUMDB='off'
cd F:\workspace\HyAgent\HyAgent
git switch impl/p0a-08-v1-wails2-workbench
cd runtime\hyagentd\workbench
wails build

# 宿主 + WebView2 进程树采样（20 s 预热，12×5 s，逐 PID 取 WS/Private 均值）
$exe = 'F:\workspace\HyAgent\HyAgent\runtime\hyagentd\workbench\build\bin\HyAgent Workbench.exe'
$root = (Start-Process $exe -PassThru).Id
Start-Sleep -Seconds 20
$samples = @()
for ($i = 0; $i -lt 12; $i++) {
  $procs = Get-CimInstance Win32_Process
  $ids = New-Object 'System.Collections.Generic.HashSet[int]'
  [void]$ids.Add($root)
  do {
    $changed = $false
    foreach ($pr in $procs) {
      if ($ids.Contains([int]$pr.ParentProcessId) -and -not $ids.Contains([int]$pr.ProcessId)) {
        [void]$ids.Add([int]$pr.ProcessId); $changed = $true
      }
    }
  } while ($changed)
  $row = foreach ($procId in $ids) {
    $gp = Get-Process -Id $procId -ErrorAction SilentlyContinue
    if ($gp) { [pscustomobject]@{ PID=$procId; Name=$gp.ProcessName;
      WS=[math]::Round($gp.WorkingSet64/1MB,1); Priv=[math]::Round($gp.PrivateMemorySize64/1MB,1) } }
  }
  $samples += , $row
  Start-Sleep -Seconds 5
}
$samples | ForEach-Object { $_ } | Group-Object Name | ForEach-Object {
  [pscustomobject]@{ Name=$_.Name
    AvgWS=[math]::Round((($_.Group | Measure-Object WS -Average).Average),1)
    AvgPriv=[math]::Round((($_.Group | Measure-Object Priv -Average).Average),1) }
} | Format-Table -AutoSize
$ids | Sort-Object -Descending | ForEach-Object { Stop-Process -Id $_ -Force -ErrorAction SilentlyContinue }

# Runtime 单独采样
$ws = Join-Path $env:TEMP 'hyagent-perf-ws'
$p = Start-Process "$env:TEMP\hyagent-perf\hyagentd.exe" -ArgumentList @('--workspace',$ws,'--port','0') -PassThru
Start-Sleep -Seconds 10
1..8 | ForEach-Object { $gp = Get-Process -Id $p.Id; "{0} WS={1:N1} Priv={2:N1}" -f $_, ($gp.WorkingSet64/1MB), ($gp.PrivateMemorySize64/1MB); Start-Sleep -Seconds 5 }
Stop-Process -Id $p.Id -Force
```

采样脚本是本次一次性探针，不属于项目结构；上段可按需重构为登记过的 scratch 工具（`#126`），但不应直接留在工作树。

## 8. 测量限制与未决观察

- **连接态未重测**：需要人工在原生文件夹对话框中选择工作区；本轮尝试用 UI Automation 驱动，但对话框控件无法稳定定位，已放弃。连接态数字仍引用历史记录 583.6 MB。
- **启动间歇性**：本机多次出现应用在 20–25 s 内退出、且未创建任何 WebView2 子进程；成功启动的实例才用于测量。原因未定位，不作为产品缺陷结论。
- **`.hyagent\runtime\viewers.lock`**：一次运行在仓库根留下该 0 B 文件；用独立 CWD 启动复现失败，原因 `UNKNOWN`。文件已删除，未据此判定缺陷。
- 采样时机器上存在其他应用的 `msedgewebview2`，已按本应用父进程树排除，不计入。
- 全部测量在本机 16C/24T/31.7 GB 上完成，不替代 4C/8GB 参考机。
- **CPU 窗口只有 110 s**：计划 5 分钟的测量中应用自行退出（这是本轮第三次观察到 20–120 s 内自行退出）。因此 CPU 数值是短窗基线，未按预算要求取 5 分钟均值；启动衰减可能抬高首几个区间的读数，但唯一显著消耗者是 browser 进程，不是本项目代码。
