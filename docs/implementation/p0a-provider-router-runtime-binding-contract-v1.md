# P0A-06 Provider Capability Router + Runtime Binding — Implementation Contract v1

Status: implementation projection（#89 的实现投影，**不是**新的 Product/Human authority）
Owner：`runtime/hyagentd/internal/provider/**`（消费 `agentloop.Provider` 边界与 Factstore V11）
对应 Proof：**TP-04** / **TP-25**（WBS V2 P0A-06）
权威来源：见 §2。任何一条语义若与本文件冲突，以 §2 列出的 accepted authority 为准。

---

## 1. Purpose

本轮交付一个**可运行**的 Provider Capability Router 与 Provider Runtime Binding：

- 统一按**能力**（不论厂商品牌）与**显式策略**路由；
- 三类 provider class 真实可路由、可调用：**cloud API**、**enterprise gateway**、**localhost/private endpoint**；
- endpoint location / transport **不改变责任**：runtime / lifecycle / resource owner 是显式事实，`localhost`
  与"HyAgent 调用了它"都不产生 HyAgent ownership；
- 凭证只通过 **credential reference** 进入请求，绝不落入持久事实、日志、诊断或序列化；
- 与既有 Native Agent Loop 的 `Provider` 边界**原样对接**（消费，不改动），Goal / Work / Execution /
  Result / Evidence / Acceptance 真值仍归 #88 / #100 / #101 / #93 所有。

## 2. Authority mapping

| 本实现语义 | Accepted authority |
|---|---|
| 内部 contract 按能力建模，不按品牌硬编码角色 | Technology Selection V3 §11 |
| official SDK first（OpenAI/Anthropic/Google）；Local/private/OpenAI-compatible 走**独立 adapter + capability probe** | Technology Selection V3 §11 |
| Provider Runtime owner != HyAgent；`localhost` 只是 endpoint location；模型权重/GPU/显存/升级/进程生命周期不进入 HyAgent Core responsibility | Technology Selection V3 §10 |
| 关系（`calls` / `connects_to` / `runs_on` / `localhost` / `integrated_with`）不得推断 ownership / lifecycle / resource / packaging / authority responsibility；UNKNOWN 合法 | Technology Selection V3 §8 · TPR-CORE-008 · TPR-MODEL-005 · Detailed Design V2 §5.1–5.3 · Architecture V3 §6.1 · Detailed Design V2 §14 |
| Provider session/thread/cache 只能是 integration state / evidence reference，不能成为 Goal canonical truth | Technology Selection V3 §11 · TPR-MODEL-005 |
| 能力路由统一，但 runtime/lifecycle/resource owner 独立保存；client/enterprise gateway/localhost 三类都要覆盖 | WBS V2 P0A-06 · TP-04 · TP-25 |
| Provider 提案不等于授权；mutation 前必须 Admission；Result/Evidence ≠ Acceptance | TPR-AGENT-005（#88 packet §5/§18）· TPR-ACC-001 |
| 本地构建 + 本地测试为默认机器验证；命令结果必须按解析/启动/退出码/语义断言判定 | AGENTS.md §Validation execution policy / #104 / #105 · HRE-20260928-027 |
| `Google Gen AI Go SDK` 用于 Google adapter（本切片未实现，见 §12） | Technology Selection V3 §11 |

## 3. Provider class（`Class`）

`CLOUD_API` / `ENTERPRISE_GATEWAY` / `LOCAL_PRIVATE_ENDPOINT`。

class 只描述**部署类别**：它既不决定 capability，也不决定 ownership。测试证明同一 capability 在不同显式策略下
可由不同 class 承载，而 Goal identity 不变（TP-04 case 2）。

## 4. Capability（声明 vs 验证）

`CapabilityProfile{Declared, Verified, Model, MaxContextTokens}`，capability 身份：
`TURN_TOOL_PROPOSAL` / `TURN_FINAL_SUMMARY` / `STRUCTURED_JSON_OUTPUT` / `STREAMING` / `LONG_CONTEXT`。

- 路由**只依赖 verified capability**；
- **声明不是验证**（R1-P0-2）：caller 传入的 `ProviderBinding.Capabilities.Verified` 在写入时被丢弃（仅在 fact
  provenance 中作为 `claimed_verified` 留痕），因此任何调用方都无法把"自述"变成"已验证"；
- **公开 `RecordProbe` 只记录可用性/标识观测**：它会把 caller 传入的 `VerifiedCapabilities`、`Attestations`、
  `ObservationID` 清空，所以一个任意的公开 API 调用只能记录"该 endpoint 有/没有应答"；
- verified 的唯一来源是**运行时的内部观测路径**：`Router.ProbeProvider` 对**该 binding 修订**执行真实有界观测，
  只有断言成立才写入 `Attestations`（每条包含 `ObservedBy`（哪个有界观测）与 `ExchangeDigest`（该次交换摘要））；
- **`GET /models` 只证明模型标识/可用性**（R1-P1-5）：它不 attest 任何 capability。capability 必须由
  **有界语义观测**断言（见 §8：结构化 JSON + 收尾回合形状断言、tool proposal 形状断言），观测使用合成 tool 标识
  `hyagent.capability.probe`，**永不执行**任何动作；
- 若某 capability 无法被验证则保持 **UNKNOWN** 并 fail closed（要求它的路由被拒），不提供"假 verified"兜底；
- 无观测时 `Declared` 只用于解释拒绝原因。

## 5. ProviderBinding（持久身份）

```text
ProviderID（identity，不允许是 URL/路径）  Class  AdapterID  DisplayName?  ServiceIdentity?
Endpoint（locator）  BaseURL?  Transport（HTTP_OPENAI_OFFICIAL_SDK / HTTP_OPENAI_COMPATIBLE）
Egress（LOCAL_ONLY / ENTERPRISE_NETWORK / PUBLIC_INTERNET）  AllowedHosts（闭集白名单）  AllowInsecure?
Credential（Kind=NONE|ENVIRONMENT_VARIABLE|FILE_REFERENCE, Name=引用名, SourceID=来源标识）
Capabilities（Declared/Verified/Model/MaxContextTokens）
Owners[]（OwnerDimension × OwnerState × OwnerParty × OwnerBasis × Source[+ManagedResourceContractID]）
Managed  ManagedResourceContractID?  ResponsibilityResourceID?  Timeout?  FallbackProviderIDs[]
Provenance（SourceDocument, Authority, RecordedBy, RecordedAt, ConfigDigest）  Revision  State  SupersededBy  RecordedAt
```

- `endpoint`/`host:port`/URL **不是 identity**（`ProviderID` 不得是 URL 或路径）。
- 每次登记要求 `SERVICE` / `RUNTIME` / `LIFECYCLE` / `RESOURCE` 四个维度**显式表态**；`UNKNOWN` 是合法表态，
  **沉默不是**（`UNKNOWN != error`，但也 `!= 可以省略`）。
- `KNOWN` 必须有 party + source；`UNKNOWN`/`CONFLICT` **不得**携带 party（不得选边）。
- `Basis` 中 `ENDPOINT_LOCATION` 与 `RELATIONSHIP` 是**禁止推导**（声明即拒绝）；`MANAGED_RESOURCE_CONTRACT`
  必须给出 contract id。
- `Managed=true` 只在：非 cloud class 且（有 managed resource contract id 或 responsibility resource id）
  且 LIFECYCLE 表态为 `KNOWN/HYAGENT` 且 basis 为 `MANAGED_RESOURCE_CONTRACT`/`RESPONSIBILITY_FACT` 时成立；
  否则拒绝。反向也拒绝：`Managed=false` 与 accepted responsibility 的 `KNOWN/HYAGENT` 生命周期矛盾时不得登记。
- egress 与 endpoint 必须自洽：`LOCAL_ONLY` 要求 loopback/private host；`http` 需显式 `AllowInsecure`；
  `PUBLIC_INTERNET` 不允许明文 http；endpoint 不得内嵌凭据；host 必须在 `AllowedHosts` 内。
- `CLOUD_API` 不得声明为 `Managed`，也不得声明 `LOCAL_ONLY`。

## 5.1 观测与 binding 修订的绑定（R1-P0-3）

`ProbeResult` 记录 `BindingFactID`、`BindingRevision`、`AdapterID`、`EndpointHost`：观测属于**被观测的那一个修订**。
`CapabilityStatus` 在读取时逐项核对（`FactID` / `Revision` / `AdapterID` 一致、可用性不是 UNREACHABLE、且 capability
被 binding 声明），否则标记 `Stale` 并给出原因；`EffectiveCapabilities` 只在非 stale 时返回 verified。
登记同一 ProviderID 的新修订（换 endpoint / credential / adapter / egress）**不会**继承旧观测：在缺少新观测前，
路由以 `PROBE_STALE` 拒绝且不会向新 endpoint 发出任何 turn（重启后同样成立）。

## 6. 凭证边界

`CredentialRef` 只保存**引用**（kind + name + source id）。`Secret` 类型刻意"不可序列化"：
`String()` / `GoString()` / `MarshalJSON()` / `LogValue()` 一律返回 `[REDACTED]`，取值只能通过显式 `Reveal()`
（仅限 adapter 构造请求时调用）。`CredentialBoundary.Resolve` 对缺失/空值/解析失败一律 fail closed（不发请求）。
持久化前还有确定性检查：引用字段或 probe detail 命中 secret 形状（`sk-`、`authorization:`、`bearer`、
`api_key=`、超长无分隔 token 等，任意位置）即拒绝写入。测试用 `ExportSnapshot` 对整个持久库断言不含字面 secret。

### 6.1 LOCAL_ONLY 的网络 zone（R2-P0-1：声明与实际出口必须一致）

`LOCAL_ONLY` 的可信性只能来自**实际目的地址**，不能来自主机字符串的形状：

- 地址分类用 `net/netip` 对**完整字面量**解析（`ParseAddressLiteral`），再以
  `IsLoopback`/`IsPrivate`（RFC1918 + IPv6 ULA）判定；4-in-6 先 `Unmap()`（`::ffff:127.0.0.1` 是 loopback，
  `::ffff:8.8.8.8` 是公网）。unspecified / link-local / multicast / 畸形 / 部分 / 八进制 / 十六进制形式一律
  **不属于本地 zone**。因此 `10.evil.example`、`127.fake.example`、`192.168.evil.example`、`172.16.evil.example`
  这类"看起来像私网"的名字**绝不被当成私网**（旧的字符串前缀判断已删除）；
- `LOCAL_ONLY` 只接受：loopback/private **字面量**，或**精确的 `localhost` / `*.localhost` 名字**。其它私网名字
  （`.local`、任意 FQDN）在获得可校验的受控解析之前一律 **UNSUPPORTED → fail closed**（不引入通用 DNS/Proxy 产品）；
- **同一条 zone 规则由两处共享执行**：binding 校验（持久化之前）与传输层请求路径；并且**在真实 dial 之前**再校验：
  LOCAL_ONLY 的 transport 由运行时显式构造（`Proxy` 强制为 nil、安装受控 `DialContext`），对目标名做解析后要求
  **每一个**解析结果都在本地 zone 内，否则 `ErrEgressDenied` 且**不发生任何连接**（DNS 重绑定/公网解析因此无法
  把请求带出本地）。字面量不做 DNS 解析，因此无法被重定向；
- **无法建立的配置直接拒绝**：透过不透明的自定义 RoundTripper、或经由会自行决定目的地的代理，LOCAL_ONLY 的
  zone 无法被 enforce ⇒ 拒绝（`ErrEgressDenied`），而不是"看起来安全"；
- **HTTP 与 HTTPS 必须走同一条受控 dial（R3-P0-1）**：Go 文档明确"When DialTLSContext is set, Dial and
  DialContext are not used"，且已弃用的 `DialTLS` 亦可覆盖标准拨号路径。因此 LOCAL_ONLY **绝不克隆**调用方传入的
  `*http.Transport` 拨号路径：运行时**全新构造** known-safe 的 `*http.Transport`（`Proxy`/`Dial`/`DialTLS`/
  `DialTLSContext`/`TLSNextProto` 一律置 nil），只从调用方复制**与目的地无关**的配置（TLS 信任与握手参数、连接
  限额），并且对携带任何"可自行派发连接"能力的配置**fail closed 拒绝**（非静默忽略）：`DialTLSContext`、`DialTLS`、
  非空 `TLSNextProto`、`Proxy`，以及关闭服务器身份校验的 `TLSClientConfig.InsecureSkipVerify`。TLS 证书校验保持
  开启（正向证明用显式受信根完成，不以关闭校验换取通过）；
- **信任边界（不得过度声称）**：`DialPolicy.ResolveAddr`/`DialContext` 与 base transport 注入属于**特权本地配置 /
  测试 DI seam**，不是不受信任的 provider 配置字段；同一进程内由任意 Go 回调实现的恶意代码无法被本 guard 证明安全，
  本 manifest 不作此声明；
- 失败分类如实：egress 拒绝**不可重试**、不是凭证错误、也不是传输重试；拒绝发生在发送请求体/凭证**之前**；
  被禁止的目的地 work turn 与 probe 计数恒为 0；
- `ENTERPRISE_GATEWAY` 是 **provider class**（部署类别），与**物理网络 egress zone** 是两件事：同一 gateway class
  可以是 loopback 端点 + `ENTERPRISE_NETWORK` 边界，也可以被要求 `LOCAL_ONLY`；决策同时、独立地报告两者。
  `ENTERPRISE_NETWORK`/`PUBLIC_INTERNET` 的 zone 语义不在本切片内做地址级强制（仅白名单 + scheme），因此**不得**被
  当作"私网保证"。

## 7. 传输与 egress

只有一个出网口：`egressGuard`（`http.RoundTripper`）。它对**所有** adapter（含官方 SDK）执行：
scheme 策略、闭集 host 白名单、`LOCAL_ONLY` 的 private-host 断言、**拒绝重定向**、剔除 Cookie。
响应体有界（默认 1 MiB，超限即契约违规）；超时可配（binding 级，默认 30s）。
`NewBoundedClientWithTransport` 允许注入 base transport（TLS 信任/代理/拨号），**不放松**任何上述策略。

失败分类：`401/403 → ErrCredentialBoundary`（不可重试）、`408/429/5xx → ErrTransportRetryable`、
其它 4xx → `ErrProviderContractViolation`、调用方取消 → `ctx.Err()`（保持取消语义）、
**per-request 超时 → 可重试传输失败**（调用方仍在等待）、网络不可达 → 可重试传输失败。

## 8. Adapter

`Adapter` = `ID` + `Transport` + `Classes` + `Turn` + `Probe`。binding 的 adapter/transport/class 必须互相匹配，
否则拒绝解析（`ADAPTER_MISMATCH`）。

| Adapter | Transport | Classes | 说明 |
|---|---|---|---|
| `openai-official-sdk-v1` | `HTTP_OPENAI_OFFICIAL_SDK` | CLOUD_API, ENTERPRISE_GATEWAY | **official OpenAI Go SDK**（`github.com/openai/openai-go v1.12.0`），复用本运行时注入的有界 client，`MaxRetries=0`（重试权归 Agent Loop），`WithBaseURL` 指向 binding endpoint |
| `openai-compatible-http-v1` | `HTTP_OPENAI_COMPATIBLE` | 全部三类 | 独立拥有的 OpenAI-compatible 有界 HTTP adapter + 显式 capability probe（Technology V3 §11 要求） |

`STREAMING` / `LONG_CONTEXT` 已建模但无 adapter 声明，因此要求它们的路由一律 fail closed（不虚构能力）。

## 9. 路由与策略（selection vs fallback）

`Policy{PinnedProviderID, ClassPreference[], RequiredCapabilities[], EgressRequirement, AllowFallback,
FallbackProviderIDs[], AllowUnreachable}`。候选顺序：显式 pin → 策略 class 顺序 → provider id 字典序
（**品牌与位置不参与排序**）。

排除检查顺序固定且可解释：**egress 边界 → 凭证边界 → verified capability → adapter → availability →
lifecycle accountability**，每个候选记录 `RouteExclusion{ProviderID, Code, Reason}`，可在
`Explain` 中完整读取。`RouteRequest.RequireKnownLifecycleOwner` 表示"该操作需要可追责的运行时 owner"：
此时 LIFECYCLE 为 `UNKNOWN` 的候选被排除（`LIFECYCLE_OWNER_UNKNOWN`），但**其它只读/不需要该责任的操作
仍可使用同一 provider**（UNKNOWN 不是错误）。

**降级（fallback）语义**：仅当出现**可重试传输失败**、策略 `AllowFallback` 为真、且 fallback 列表**显式声明**
（binding 或 policy）时才尝试；授权/契约/能力/取消**永不**降级。降级只换 provider，不换 Goal identity，
不重放任何外部动作，并在 `RouteDecision.FallbackFrom` 与 reasons 中留痕。

### 9.1 不可变选路与 TOCTOU 防护（R1-P0-4）

`selectBinding` 是唯一的准入计算：它把通过全部 gate 的**那一个 binding 修订**（连同 adapter、capability profile、
probe fact）作为不可变 `selection` 返回。`Prepare`：

1. 用该 `selection` 构造请求——有界 client（其 egress guard/白名单来自**被准入的** binding）、adapter、credential
   引用全部取自 `selection`，因此即使存储随后变化，请求也无法越过被批准的策略（不可能"执行另一个修订"）；
2. 在派发前**确认**该修订仍是 current（逐项比较 `FactID`/`Revision`/adapter/transport/class/egress/endpoint/
   credential/state）；不一致即 `ErrBindingChanged` 并**拒绝派发**，不执行新修订。

Egress 要求、credential、capability、probe 新鲜度、managed grounding、currentness 全部在 `selection` 上检查。
`EgressRequirement` 以 `<=` 比较：binding 的 egress 不能比要求更宽松。

## 10. 与 Native Agent Loop 的集成

`RouterProvider` 实现既有 `agentloop.Provider.Turn(ctx, ProviderRequest)`（**接口未改动**）：

- 输入：loop 由**持久事实**重建的最小上下文（GoalID/Revision、GuardState、Allowed/Forbidden/Blocked work、
  Work 状态、Required/Recent evidence、StopConditions、声明工具）；provider session 只作为 integration hint。
- 输出：`ProviderResponse{SessionID, Proposals, Final, Summary}`；proposal 只是提案，Admission 由 Goal Guard 执行。
- 回合协议（严格、有界）：单个 JSON 对象 `{"final":bool,"summary":string,"proposals":[{action_id,tool_id,target_resource_id,args}]}`；
  空 body、非 JSON、final+proposals 并存、既不提案也不收尾、未声明 tool、超界参数、secret 形状参数
  一律 `ErrProviderContractViolation`（不可重试）。
- 重试分类桥接：可重试传输失败包装为 `agentloop.ErrProviderUnavailable`（沿用 #88 既有重试语义），
  其它错误原样上报；取消保持取消。
- 诊断：`Observations()` 返回有界、脱敏的 `TurnObservation`（Goal/Work/Execution 身份、provider、model、
  session、outcome、latency、exclusions）；**不持久化** provider 往返内容，Goal truth 不受影响。

## 11. 持久化与 currentness

复用 Factstore V11 通用事实 + current projection，**SchemaVersion 仍为 11，无 migration，无新表**：

| kind | subject key | 含义 |
|---|---|---|
| `provider.binding` | provider id | 当前 binding 修订（含 supersedes 关系边） |
| `provider.probe` | provider id | 当前 capability/availability 观测 |
| `provider.index` | 常量 | 当前 provider id 清单（Factstore 无 scan API，故显式维护索引） |

supersession：`SupersedeBinding` 写入新的、标记 `SUPERSEDED` 的修订（历史保留、可审计），并从索引移除；
读路径 `CurrentBinding` 返回该投影且 `Current()==false`，路由按 `BINDING_STALE` 拒绝，**不得静默复用**；
重新登记同一 ProviderID 产生新修订并恢复 current。重启后 binding/probe/当前性/不变量全部一致。

## 11.1 R1 Owner 复审后的修正（#89 R1）

1. **Managed 不能自证**（R1-P0-1）：默认 `Open()` / `OpenWithOptions(..., Options{})` 现在**总是**在同一工作区
   打开 accepted #93 responsibility registry，因此默认路径也能校验；`Managed=true` 必须同时满足：binding 具名
   responsibility resource 与 managed-resource-contract evidence、该契约 evidence **current 且未被 supersede**、
   覆盖 LIFECYCLE 维度且其 managed resource 一致、并且 #93 当前对 LIFECYCLE 报 `KNOWN/HYAGENT`、其授权 evidence
   **current**。契约 id、`OwnerFact.Basis`、`Source`、`Provenance.Authority` 都**不是**授权。拒绝时**不写入任何
   durable managed fact**（不在 index 中）。此外**消费时复核**：授权 evidence 一旦被 supersede，路由以
   `MANAGED_GROUNDING_INVALID` 拒绝，重新观测 capability 也不能修复。
2. **声明不能充当验证**（R1-P0-2）：见 §4。公开 `RecordProbe` 不再能铸造 verified。
3. **观测绑定修订**（R1-P0-3）：见 §5.1。
4. **不可变选路**（R1-P0-4）：见 §9.1。为可确定性复现该竞态，`RouterConfig` 提供 `BeforeConfirm` 测试 seam
   （在准入之后、派发确认之前执行）；它**不能**放松任何 gate，生产路径为 nil。`RouterConfig.ReadBinding` 为可选
   读 seam。
5. **模型清单不等于能力**（R1-P1-5）：见 §4/§8。观测请求随基线：`1 × GET /models` + `2 × POST chat/completions`
   （结构化/收尾形状断言 + tool proposal 形状断言），全部有界、无动作执行；capability 无法被断言时保持 UNKNOWN。

## 12. 未实现 / 明确不做（不得被读作已支持）

- **未实现的 adapter**：Anthropic official Go SDK、Google Gen AI Go SDK（Technology V3 §11 列为默认方向，
  TP-04/25 不要求本切片内生产完备）。任何"支持 Anthropic/Google"的说法都不成立。
- 未实现：provider 经济性/成本路由、通用 fallback 网、生产 secret store（当前仅 env/file 引用 + 注入式 resolver）、
  streaming、长上下文专用策略、模型目录、model routing、API key 管理、MCP（#90）、Desktop（#91）、
  正向恢复/No-op 授权（#130）、#126 治理机制。
- 不管理任何第三方运行时：不安装/启动/升级本地模型服务，不下载权重，不做容器/服务管理。

## 13. Explicit non-goals

不新增 Factstore 语义或 schema；不改 Goal Guard / Requirement Realization / Responsibility / Agent Loop
的既有语义；不引入 IAM/RBAC/policy DSL；不做通用插件框架或模型管理器；不改变 Acceptance 只能由
#101 verified authority path 产生的规则；不为通过测试而发明权限。

## 14. TP-04 / TP-25 acceptance（本切片实际执行）

| 项 | 测试 |
|---|---|
| TP-25 三类 class 真实路由 + 真实调用（含 official SDK 走 TLS 本地服务） | `TestTP25ThreeClassesRouteAndInvoke` |
| TP-25 endpoint location 不改变责任；显式策略下同能力换 class 而 Goal identity 不变 | `TestTP25EndpointLocationDoesNotChangeResponsibility` |
| TP-25 localhost/关系不得声明 HyAgent ownership（managed 无据、locality、relation 均拒绝） | `TestTP25LocalBindingCannotClaimHyAgentOwnership` |
| TP-25 managed 必须由 accepted responsibility 支撑；不得与 accepted 投影矛盾 | `TestTP25ManagedLocalRuntimeRequiresResponsibilityEvidence` |
| TP-04 1 cloud 由 capability+egress+credential 选中，真实调用 + 有界响应 | `TestTP04Case1CloudSelectedByCapabilityEgressAndCredential` |
| TP-04 2 enterprise gateway 走显式策略，认证传输边界，Goal identity 稳定 | `TestTP04Case2EnterpriseGatewayRoutesByPolicyWithStableGoalIdentity` |
| TP-04 3 localhost/private 默认 EXTERNAL/USER 边界，`Managed=false` | `TestTP25ThreeClassesRouteAndInvoke` / `TestTP04Case9ObservationDoesNotBecomeOwnershipAcrossRestart` |
| TP-04 4 能力不符 / binding 缺失或陈旧 / 需要责任但 UNKNOWN / egress 不允许 / 无凭证 → fail closed 且零网络动作 | `TestTP04Case4FailClosedMatrix` |
| TP-04 5 切换/丢失 provider 不改 Goal/Work/Result/Evidence；可重试失败才降级 | `TestTP04Case5…`（router 级）· `TestTP04Case5ProviderSwitchAndTransportLossKeepDurableTruth`（loop 级） |
| TP-04 6 timeout / cancel / unavailable 分类可复现；失败不成 PASS | `TestTP04Case6FailureClassificationIsReproducible` |
| TP-04 7 凭证脱敏（持久库、序列化、诊断） | `TestTP04Case7…` ×3 · `TestCredentialBoundaryFailClosed` |
| TP-04 8 重启重建 binding/probe 与 currentness，陈旧不复用 | `TestTP04Case8…` ×2 |
| TP-04 9 关系/观测不产生 ownership | `TestTP04Case9ObservationDoesNotBecomeOwnershipAcrossRestart` |
| TP-04 10 端到端：router 满足 `agentloop.Provider`，Admission→执行一次→Result/Evidence→Work 完成 | `TestTP04Case10RouterProviderDrivesTheRealAgentLoop` |
| TP-04 11 两个防漂移负向：正向 No-op 仍 UNSUPPORTED；UNCERTAIN 同一逻辑 mutation 跨 provider 切换仍被围栏 | `TestTP04Case11…` ×2 |
| R1-P0-1 自证 managed 被拒（默认构造路径）+ 零持久化 + 消费时 stale 授权失效 | `TestR1P01ManagedClaimCannotBeSelfAuthorized` · `TestR1P01StaleResponsibilityGrantCannotAuthorizeManagement` |
| R1-P0-2 caller `Verified` 与伪造 `RecordProbe` 都不能铸验证 + 真实观测后可用 | `TestR1P02CallerVerifiedCapabilityCannotMintVerification` |
| R1-P0-3 观测绑定精确修订；换 endpoint 后（含重启）不可路由且零 turn；重新观测后可用 | `TestR1P03ProbeIsBoundToTheExactBindingRevision` |
| R1-P0-4 准入与派发之间的替换不被执行（egress 放宽 / credential 变更 / adapter 变更），正常路径不受影响 | `TestR1P04BindingChangeBetweenAdmissionAndDispatch` |
| R1-P1-5 `/models` 不等于能力；断言成立的语义观测才验证；探测不执行动作 | `TestR1P05ModelListingIsNotCapability` |
| R2-P0-1 zone 分类（含 `10.evil.example` 等前缀误导、相邻公网、畸形/八进制、公网 v4/v6、link-local/unspecified/multicast） | `TestR2P01ZoneClassification` |
| R2-P0-1 LOCAL_ONLY 注册期拒绝非本地（零持久化、零观测） | `TestR2P01RegistrationRejectsNonLocalLocalOnly` |
| R2-P0-1 诚实字面量（loopback/RFC1918/ULA）注册并通过真实 loopback 观测 + 真实 work turn | `TestR2P01HonestLocalLiteralsRegisterAndServe` |
| R2-P0-1 IPv6 loopback 端到端（宿主支持时） | `TestR2P01IPv6LoopbackServesTurns` |
| R2-P0-1 dial-time zone：公网解析 / 重绑定被拒且零连接；同一 seam 下 loopback 解析可通过；伪造 URL 被拒 | `TestR2P02DialTimeZoneCheckBlocksPublicResolution` |
| R2-P0-1 不透明 transport / 代理无法建立 zone ⇒ 拒绝 | `TestR2P02OpaqueTransportCannotClaimLocalOnly` |
| R2-P0-1 gateway class 与 egress zone 分离（loopback + ENTERPRISE_NETWORK 合法；公网字面量不得声明 LOCAL_ONLY） | `TestR2P02EnterpriseGatewayClassIsNotEgressZone` |
| R2-P0-1 egress 拒绝的分类如实（不可重试/非凭证），且拒绝发生在发送之前 | `TestR2P02TransportFactsStayHonest` |
| R3-P0-1 LOCAL_ONLY HTTPS：`DialTLSContext` / 弃用 `DialTLS` / `TLSNextProto` / `Proxy` / `InsecureSkipVerify` 一律拒绝，hook 零调用、零拨号、端点零请求（含路由路径与 work turn） | `TestR3P01UnsafeHTTPSHooksAreRefused` |
| R3-P0-1 HTTPS 下的公网/混合解析被拒（带凭证与请求体的 POST 亦不例外） | `TestR3P01HTTPSZoneCheckBlocksPublicResolution` |
| R3-P0-1 真实本地 HTTPS 正向：显式受信根、受控 dial 为唯一路径、观测 1 models + 2 probe turn、1 次 work turn 且凭证经该路径送达 | `TestR3P01RealLocalHTTPSWorksThroughTheZonedDial` |
| R3-P0-1 不过度拒绝：仅含目的地中立配置（信任根/限额）的 transport 被接受，且构造出的 zoned transport 无任何 dispatch hook | `TestR3P01SafeLocalTransportConfigurationIsStillAccepted` |

## 15. Query / Explain

- `Explain(RouteRequest) → RouteDecision`：被选中的 provider/adapter/class/绑定修订/egress/credential 引用/
  availability/probe 事实 id/Goal identity/理由/全部排除原因（不触发任何网络动作）。
- `Registry.CurrentBinding / Bindings / CurrentProbe / EffectiveCapabilities / ExportSnapshot`。
- `RouterProvider.Observations / LastObservation`：脱敏回合诊断。

## 16. Invalidation / supersession

binding 变更=新修订（含 supersedes 边）；退役=显式 supersession（终态）；probe 每次覆盖当前观测；
capability 变更必须来自新的真实 probe，不得由配置声明直接"升级"为 verified。
