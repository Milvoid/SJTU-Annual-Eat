# 思源码 · 年度回顾

一餐一饭，一年又一年。用校园卡消费记录，回看你在交大的日常。

## 下载与打开

到 [下载页面](https://github.com/Milvoid/SJTU-Annual-Eat/releases/) 选择与你电脑对应的版本。本仓库是 2026 迭代源码，尚未发布的版本需自行构建。

- **Mac**：Apple 芯片选 `macOS-arm64.zip`，Intel 芯片选 `macOS-amd64.zip`。解压后打开 `.app`，也可以先拖入「应用程序」。
- **Windows**：下载 `windows-amd64.exe`，双击打开。
- **Linux**：下载 `linux-amd64`，赋予可执行权限后运行。

程序会自动打开浏览器。Mac 首次打开如果被系统拦截，请先尝试打开一次，再到「系统设置 → 隐私与安全性 → 仍要打开」放行。

## 三步，看见你的一年

1. 点 **用 jAccount 登录**，在新标签页完成学校登录。
2. 登录后会跳到网络信息中心（`net.sjtu.edu.cn`）。复制地址栏的**完整地址**，回到本页任意位置按 **⌘V / Ctrl+V**。也可以粘贴到输入框。
3. 稍等片刻，报告就会出现在当前页面。向下滚动，回看这一年。

默认查询今年 1 月 1 日至今。「自定义范围」可以调整日期。「详细信息」会显示操作状态；地址失效时，重新登录并复制新地址即可。

报告上方可以 **下载报告**（单个 HTML 文件，无需联网也能打开）或 **导出原始数据**（JSON）。报告最后一页适合竖版截图留念。已有 JSON 文件可以从启动页下方的「导入已有数据」进入。

结束后点 **完成 / 退出**，或直接关闭页面，程序会在空闲五分钟后自动退出。下载的报告可以继续独立查看。

## 关于数据

密码只输入在学校 jAccount 页面。消费记录只从学校服务读取，在本机内存中生成报告，不上传到本项目的服务器，也不默认保存 JSON。导出文件含个人消费记录，请自行保管。

统计沿用原版口径：排除充值、电瓶车、游泳、核减、浴室、教材科、校医院及充电桩等记录；班车归并为「班车」并保留。早餐为 6–9 时、午餐为 11–14 时、晚餐为 17–19 时（不含结束整点），按消费笔数计次。时间均按北京时间。

单年查询使用所选年份；导入或跨年查询使用有效记录最多的年份，同票取较新年份。跨年数据仍全部参与统计，月度图按月份汇总，与原版一致。

## 开发与本地构建

仅依赖 Go 标准库，使用 Go 1.25.4 或更新版本。四平台交叉编译无需 C 工具链。macOS `.app` 打包需要系统自带的 `sips`、`iconutil` 和 `codesign`。

源码中的凭据始终为空。在仓库根目录创建 `credentials.local`（已被 Git 忽略），仅在本地填入自己的授权客户端凭据：

```sh
CLIENT_ID='你的 client ID'
CLIENT_SECRET='你的 client secret'
```

```sh
chmod 600 credentials.local
./scripts/build.sh
```

脚本通过 Go `-ldflags -X` 注入凭据，不打印凭据。请勿使用 `bash -x`。构建产物包含使用该客户端所必需的配置；本地凭据文件、产物、预览及真实消费数据均不提交。

产物位于 `build/`：macOS arm64 / amd64 可执行文件、对应 `.app` 与 `.zip`、Windows amd64（GUI 子系统，不弹控制台）、Linux amd64。macOS 默认仅做本地 ad-hoc 签名，未公证。

可选 Developer ID 签名与公证（需提前将公证账户配置为 notarytool keychain profile）：

```sh
DEVELOPER_ID='Developer ID Application: …' NOTARY_PROFILE='你的 profile 名称' ./scripts/build.sh
```

启用时脚本依次执行 hardened runtime 签名、公证提交并等待、staple，再生成分发 ZIP。未设置时跳过公证。本项目不会自动上传到 GitHub 或发布 Release。

```sh
/usr/local/go/bin/go test ./...
/usr/local/go/bin/go vet ./...

# 无需登录，从已有 JSON 生成离线报告
/usr/local/go/bin/go run . cli -input preview/eat-data.json -output preview/report.html

# 导入后直接在本地网页展示
/usr/local/go/bin/go run . -input preview/eat-data.json

# 用注入凭据后的程序走命令行粘贴流程（需要桌面浏览器）
./build/SJTU-Annual-Eat-darwin-arm64 cli -start 2026-01-01 -output report.html
# 可选 -end YYYY-MM-DD、-export eat-data.json；默认不导出 JSON
```

Windows 分发版双击不显示控制台；带 `cli` 子命令时会连接控制台。在命令提示符中可用 `start /wait "" SJTU-Annual-Eat-windows-amd64.exe cli` 等待交互结束。`go run .` 未注入凭据时仍可导入 JSON，登录会提示缺少配置。`-no-open` 可用于本地调试，终端仅输出本地页面地址。

授权回调固定为 `https://net.sjtu.edu.cn`，因此保留复制跳转地址的步骤。真实登录仍需在校园账号上验证。

## 致谢

特别感谢来自 Boar 大佬的帮助。

以及感谢本仓库帮忙修代码的 Contributors。
