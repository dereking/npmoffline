# NPM Offline Environment

跨平台离线 NPM 环境安装工具。自动下载 NVM、Node.js、npm 包和 QMD 模型，生成各平台的自解压安装程序。

## 功能特性

- 自动下载并打包 NVM、Node.js 和指定 npm 包
- 支持 QMD 本地模型（embedding、rerank、generate）
- 生成跨平台安装程序（Linux、macOS、Windows）
- 模型缓存到 `~/.cache/qmd/models/`（Linux/macOS）或 `%LOCALAPPDATA%\qmd\models\`（Windows）

## 项目结构

```
npmoffline/
├── cmd/
│   ├── install/          # 安装程序源码（用户直接运行）
│   └── pack/             # 打包工具源码（开发者生成 installer）
├── install-linux.sh      # Linux 安装脚本
├── install-macos.sh      # macOS 安装脚本
├── install-windows.ps1    # Windows 安装脚本
├── config.yaml           # 配置文件
├── build.sh / build.bat  # 编译脚本
├── run.sh / run.bat      # 一键打包脚本
└── dist/                 # 输出的 installer 目录
```

## 使用方法

### 1. 修改配置

编辑 `config.yaml`：

```yaml
# 待安装的全局 npm 包
npm_packages:
  - yarn
  - pnpm
  - typescript
  - ts-node
  - nodemon
  - pm2
  - concurrently
  - @tobilu/qmd

# QMD 模型配置（可选）
qmd_models:
  embed:
    repo: "ggml-org/embeddinggemma-300M-GGUF"
    file: "embeddinggemma-300M-Q8_0.gguf"
  rerank:
    repo: "ggml-org/Qwen3-Reranker-0.6B-Q8_0-GGUF"
    file: "qwen3-reranker-0.6b-q8_0.gguf"
  generate:
    repo: "tobil/qmd-query-expansion-1.7B-gguf"
    file: "qmd-query-expansion-1.7B-q4_k_m.gguf"
  cache_dir: "$HOME/.cache/qmd/models"

# Node 版本
node_version: "20"

# NVM 配置
nvm:
  version: "0.39.7"
  install_dir: "$HOME/.nvm"

# 安装目标目录
install_target: "$HOME/npm-offline-packages"
```

**配置说明：**

| 配置项 | 说明 |
|--------|------|
| `npm_packages` | 要安装的 npm 包列表，支持普通包和 scoped 包（如 `@tobilu/qmd`） |
| `qmd_models` | QMD 模型的 HuggingFace 仓库和文件名 |
| `node_version` | Node.js 版本，默认为 20 |
| `nvm.version` | NVM 版本 |
| `install_target` | npm 包的安装目标目录 |

### 2. 编译工具

**Linux/macOS：**
```bash
./build.sh
```

**Windows：**
```cmd
build.bat
```

输出到 `bin/` 目录：
```
bin/
├── install-linux-amd64/install
├── install-darwin-arm64/install
├── install-darwin-amd64/install
├── install-windows-amd64/install.exe
├── pack-linux-amd64/pack
├── pack-darwin-arm64/pack
├── pack-darwin-amd64/pack
└── pack-windows-amd64/pack.exe
```

### 3. 生成 Installer

**Linux/macOS：**
```bash
./run.sh
```

**Windows：**
```cmd
run.bat
```

输出的 installer 保存在 `dist/` 目录：
```
dist/
├── npm-offline-linux-amd64.sh
├── npm-offline-macos-arm64.sh
├── npm-offline-macos-amd64.sh
└── npm-offline-windows-amd64.exe
```

### 4. 使用 Installer

**Linux/macOS：**
```bash
chmod +x npm-offline-linux-amd64.sh
./npm-offline-linux-amd64.sh
```

**Windows：**
```powershell
.\npm-offline-windows-amd64.exe
```

安装过程会自动：
1. 安装 NVM 到 `~/.nvm`
2. 安装 Node.js
3. 安装配置的 npm 包
4. 复制 QMD 模型到缓存目录

## 原理

### 打包原理

`pack` 工具创建的是 **self-extracting archive**（自解压档案）：

```
┌─────────────────────────────────────┐
│  Shell Script (extractor)           │  ← 10 行提取脚本
├─────────────────────────────────────┤
│  gzip compressed tarball             │  ← 包含所有资源
│  ├── config.yaml                    │
│  ├── install-*.sh / install-*.ps1   │
│  ├── nvm.tar.gz                     │
│  ├── packages/*.tgz                 │
│  └── models/*.gguf                  │
└─────────────────────────────────────┘
```

**Linux/macOS 执行流程：**
1. Shell 脚本跳过前 10 行（自解压代码）
2. 用 `gzip -dc | tar -xf` 解压到 `/tmp/npm-offline`
3. 执行对应的安装脚本

**Windows 执行流程：**
1. 批处理脚本提取第 10 行之后的数据到 `data.tar.gz`
2. 用 PowerShell `Expand-Archive` 解压
3. 执行 `install-windows.ps1`

### 安装原理

安装脚本执行以下步骤：

1. **解压 NVM**：将 `nvm.tar.gz` 解压到 `$HOME/.nvm`
2. **安装 Node.js**：通过 NVM 安装指定版本
3. **安装 npm 包**：用 `npm install -g <package>.tgz` 从本地包安装
4. **复制 QMD 模型**：将打包的模型文件复制到缓存目录

### 模型缓存位置

| 平台 | 路径 |
|------|------|
| Linux | `~/.cache/qmd/models/` 或 `$XDG_CACHE_HOME/qmd/models/` |
| macOS | `~/.cache/qmd/models/` 或 `$XDG_CACHE_HOME/qmd/models/` |
| Windows | `%LOCALAPPDATA%\qmd\models\` |

## 发布方法

### 发布到 GitHub

1. 确保所有更改已提交
2. 创建 git tag：
   ```bash
   git tag -a v1.0.0 -m "Release v1.0.0"
   git push origin v1.0.0
   ```
3. 使用 GitHub Releases 上传 `dist/` 目录下的 installer

### 发布到内部文件服务器

将 `dist/` 目录下的 installer 复制到文件服务器或内部仓库。

## 注意事项

1. **平台兼容性**：每个平台只能打包该平台的 installer（如 Windows 上无法打包 Linux installer）
2. **模型大小**：QMD 模型约 2GB，打包和传输需要较长时间
3. **网络需求**：首次打包需要联网下载 npm 包和 HuggingFace 模型
4. **离线安装**：打包后的 installer 可完全离线安装

## 故障排查

### 打包失败

检查 `config.yaml` 语法是否正确，确认网络连接正常。

### 安装失败

查看安装日志，检查：
- NVM 是否正确安装到 `~/.nvm`
- Node.js 版本是否正确
- npm 包是否完整

### QMD 模型未加载

确认模型已正确复制到缓存目录，可通过以下命令验证：
```bash
ls ~/.cache/qmd/models/
```