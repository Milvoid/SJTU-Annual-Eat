# 思源码年度报告

## 下载与打开

1. 打开[下载页面](https://github.com/Milvoid/SJTU-Annual-Eat/releases/)，选择对应系统的文件。
2. macOS 上，Apple 芯片选 arm64，Intel 芯片选 amd64。解压 ZIP，把应用拖入「应用程序」后打开。Windows 上双击 EXE。Linux 上给下载的文件添加执行权限后运行。
3. 在自动打开的本地网页中按以下步骤操作。

## 生成和保存报告

1. 如需调整日期，先展开「时间范围」设置起止日期。
2. 点击「登录 jAccount」，在学校页面完成登录。跳转到网络信息中心后，复制地址栏的完整地址。
3. 回到本地页面，按 ⌘V 或 Ctrl+V。也可以展开「手动粘贴」，输入地址后点「生成报告」。
4. 页面跳转后滚动阅读。在汇总页下方点「下载报告」保存离线 HTML，或点「导出原始数据」备份。离线 HTML 内含可导出的原始流水，请自行保管。分享汇总时请使用截图。
5. 再次生成时打开程序，可在「导入已有数据」中选择备份文件。使用完毕后关闭网页。

## 开发与本地构建

仅依赖 Go 标准库，使用 Go 1.25.4 或更新版本。四平台交叉编译无需 C 工具链。macOS `.app` 打包需要系统自带的 `sips`、`iconutil` 和 `codesign`。

网页字体子集和 OFL 许可证位于 `assets/fonts/`。`go build` 可直接使用已提交的子集。运行四平台脚本前，使用 `python3 -m pip install "fonttools[woff]"` 安装子集工具。脚本首次从固定版本的 ChillJinshuSong 和 Google Fonts 下载并校验字体，后续使用 `build/font-sources/` 缓存离线生成。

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

### 在签名人的 Mac 上签名与公证

1. 将构建好的 ZIP 和 `scripts/sign-macos.sh` 交给签名人。在 Mac 上解压 ZIP，保留一份原始包。脚本会修改指定的应用。
2. 安装 Xcode 命令行工具，将签名人自己的 Developer ID Application 证书及其私钥安装到登录钥匙串。用 `security find-identity -v -p codesigning` 查看签名身份。
3. 设置下列环境变量。在终端按提示为钥匙串配置公证凭据，使用该团队的 Apple ID 与 App 专用密码。

```sh
export BUNDLE_ID='<应用的 Bundle ID>'
export TEAM_ID='<开发者团队 ID>'
export SIGN_IDENTITY='<证书身份或 SHA-1 指纹>'
export NOTARY_PROFILE='<本机钥匙串配置名>'
xcrun notarytool store-credentials "$NOTARY_PROFILE" --apple-id '<签名人的 Apple ID>' --team-id "$TEAM_ID"
```

4. 执行脚本，等待公证通过并附加票据。验证后重新打包已签名的应用分发。

```sh
app='./SJTU-Annual-Eat-macOS-arm64.app'
bash ./sign-macos.sh "$app"
spctl --assess --type execute --verbose=4 "$app"
ditto -c -k --keepParent "$app" signed-app.zip
```

### 开发检查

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
