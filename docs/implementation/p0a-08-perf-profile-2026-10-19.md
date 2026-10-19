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

## 3. 结果 B — `hyagentd` 单独空闲

| 指标 | 值 |
|---|---:|
| 平均 WS | 67.8 MB |
| 平均 Private | 47.8 MB |
| 采样次数 | 8 |

Runtime 是被测组件中最轻的一个。

## 4. 组合下限（未连接态相加，非连接态实测）

| 组成 | WS (MB) | Private (MB) |
|---|---:|---:|
| Workbench 宿主 | 31.0 | 51.8 |
| WebView2（7 进程） | 394.2 | 152.3 |
| `hyagentd` | 67.8 | 47.8 |
| **合计** | **493.0** | **251.9** |

历史连接态记录为 **583.6 MB**（`HYDEC-20261019-001` 引用值）。它与「WS 合计 493 + 连接后 WebView2 增长约 90」吻合；与 Private 口径（下界 252）不相符。因此该历史数字**最可能是 WS 合计**，但原始记录未标注口径。

## 5. 结论

1. **WebView2 是绝对主项**：仅初始界面就占 394.2 MB WS，是 512 MB 预算的 **77 %**，而宿主机只占 31.0 MB。
2. **Runtime 不是问题**：`hyagentd` 空闲 67.8 MB WS / 47.8 MB Private；把它优化到 0 也无法弥补 WebView2 的占用。
3. **口径决定结论**：
   - 若门槛按 **WS** 计：静态下限 493 MB，仅剩 19 MB 给连接态数据，**结构上不可达**；返工只能减少浏览器进程或移除嵌入式 Chromium。
   - 若门槛按 **Private** 计：静态下限 251.9 MB，有约 260 MB 余量；连接态是否达标可用一次真实测量直接判定。
4. **验收定义存在事实缺口**：`desktop-install-runtime-resource-budget-v1` 要求同时记录 WS、Private 与共享页处理方式，但未指明哪一个是 512 MB 的门禁口径，历史证据也没有标注。**这不是撤回 `PERF FAIL`，也不是要求上调预算**；它说明当前返工没有可判定的目标。

## 6. 返工建议（Owner，未执行）

- 不先做投机性优化。先固定门禁口径（`ACCEPTANCE_CHANGE`，需 Human Authority）：本次不改变 512 MB 阈值，只确认用哪个计量。
- 口径定为 **WS** → 返工候选只剩两类：减少 WebView2 进程模型（可行性需实测，可能仍不可达）或移出嵌入式 Chromium（`AUTHORITY_CHANGE`，需新的技术决策）。
- 口径定为 **Private** → 立即补一次真实连接态测量即可判定；无需先改代码。
- 无论哪种口径，4C/8GB 参考机与 8 h 曲线仍需单独窗口，不能用本机 16C/24T 代替。

## 7. 可复现命令

```powershell
# 构建（Wails v2.16.0）
$env:PATH='C:\Users\maoxu\sdk\bin;C:\Qt\Tools\mingw1310_64\bin;C:\Users\maoxu\sdk\go1.27.1\go\bin;'+$env:PATH
$env:GOPROXY='https://goproxy.cn,direct'; $env:GOSUMDB='off'
cd F:\workspace\HyAgent\.wt-142\runtime\hyagentd\workbench
wails build

# 宿主 + WebView2 进程树采样（20 s 预热，12×5 s，逐 PID 取 WS/Private 均值）
$exe = 'F:\workspace\HyAgent\.wt-142\runtime\hyagentd\workbench\build\bin\HyAgent Workbench.exe'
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
