# GoingLedger Android 打包与同步使用指南

本指南将指导您如何将应用打包并在 Android 手机上配合腾讯云 COS 使用。

## 1. 环境准备

在开始打包前，请确保您的开发环境已准备就绪：

-   **Go**: 1.16+
-   **Android SDK**: 已配置 `ANDROID_HOME`。
-   **NDK**: Fyne 打包 Android 需要 NDK 环境。
-   **Fyne 命令行工具**:
    ```bash
    go install fyne.io/fyne/v2/cmd/fyne@latest
    ```

## 2. 打包 Android APK

在项目根目录下运行以下命令进行打包：

```bash
fyne package -os android -appID com.yourdomain.goingledger -icon icon.png
```

-   `-appID`: 应用的唯一标识。
-   `-icon`: 应用图标文件。

打包完成后，根目录下会生成一个 `.apk` 文件。

## 3. 腾讯云 COS 配置步骤

1.  **登录腾讯云控制台**，进入对象存储 (COS)。
2.  **创建存储桶 (Bucket)**：务必选择合适的地域。
3.  **获取凭据**：
    -   在“访问管理” -> “API 密钥管理”中获取 `SecretID` 和 `SecretKey`。
4.  **在 GoingLedger 中配置**：
    -   安装并启动 APK。
    -   进入“同步同步”标签页。
    -   输入 `SecretID`、`SecretKey`。
    -   输入存储桶 URL。**注意**：URL 格式应包含 `https://`，例如：`https://my-bucket-123456789.cos.ap-guangzhou.myqcloud.com`。
5.  **测试保存**：点击“保存并测试连接”。

## 4. 同步数据说明

-   **首次使用**：如果您在 PC 端已有数据，请先在 PC 端点击“上传本地数据至云端”。
-   **换机同步**：在另一台设备（如手机）上，安装应用，配置好 COS，然后点击“从云端下载数据至本地”。
-   **注意事项**：
    -   本项目采用简单覆盖策略，暂不支持多端实时合并。
    -   建议在更换设备操作前，按需点击上传/下载。
    -   手机端数据文件由于存储在系统私有目录，普通文件管理器可能无法直接访问，建议始终依赖内置的 COS 同步。
