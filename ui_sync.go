package main

import (
	"fmt"
	"net/url"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func makeSyncTab() fyne.CanvasObject {
	// 配置输入项
	secretIDEntry := widget.NewEntry()
	secretIDEntry.SetPlaceHolder("SecretID")
	secretIDEntry.SetText(myApp.Preferences().StringWithFallback("cos_secret_id", ""))

	secretKeyEntry := widget.NewPasswordEntry()
	secretKeyEntry.SetPlaceHolder("SecretKey")
	secretKeyEntry.SetText(myApp.Preferences().StringWithFallback("cos_secret_key", ""))

	bucketURLEntry := widget.NewEntry()
	bucketURLEntry.SetPlaceHolder("存储桶 URL (例如 https://example-1234.cos.ap-guangzhou.myqcloud.com)")
	bucketURLEntry.SetText(myApp.Preferences().StringWithFallback("cos_bucket_url", ""))

	saveBtn := widget.NewButtonWithIcon("保存并测试连接", theme.DocumentSaveIcon(), func() {
		opts := COSOptions{
			SecretID:  secretIDEntry.Text,
			SecretKey: secretKeyEntry.Text,
			BucketURL: bucketURLEntry.Text,
		}

		// 简单校验 URL
		if _, err := url.Parse(opts.BucketURL); err != nil {
			dialog.ShowError(fmt.Errorf("无效的 URL 格式"), myWindow)
			return
		}

		err := TestCOSConnection(opts)
		if err != nil {
			dialog.ShowError(fmt.Errorf("连接失败: %v", err), myWindow)
			return
		}

		// 保存到偏好设置
		myApp.Preferences().SetString("cos_secret_id", opts.SecretID)
		myApp.Preferences().SetString("cos_secret_key", opts.SecretKey)
		myApp.Preferences().SetString("cos_bucket_url", opts.BucketURL)

		dialog.ShowInformation("成功", "连接测试通过并已保存配置", myWindow)
	})

	// 同步操作
	statusLabel := widget.NewLabel("上次同步状态: " + myApp.Preferences().StringWithFallback("last_sync_status", "未同步"))
	timeLabel := widget.NewLabel("上次同步时间: " + myApp.Preferences().StringWithFallback("last_sync_time", "从未"))

	uploadBtn := widget.NewButtonWithIcon("上传本地数据至云端", theme.UploadIcon(), func() {
		dialog.ShowConfirm("确认上传", "这会覆盖云端已有的数据文件，确定吗？", func(ok bool) {
			if ok {
				err := UploadToCOS()
				if err != nil {
					dialog.ShowError(err, myWindow)
				} else {
					statusLabel.SetText("上次同步状态: 上传成功")
					timeLabel.SetText("上次同步时间: " + myApp.Preferences().String("last_sync_time"))
					dialog.ShowInformation("成功", "数据已上传至 COS", myWindow)
				}
			}
		}, myWindow)
	})

	downloadBtn := widget.NewButtonWithIcon("从云端下载数据至本地", theme.DownloadIcon(), func() {
		dialog.ShowConfirm("确认下载", "这会覆盖本地当前的记账数据，建议下载前先手动备份 CSV，确定吗？", func(ok bool) {
			if ok {
				err := DownloadFromCOS()
				if err != nil {
					dialog.ShowError(err, myWindow)
				} else {
					// 下载后由于文件内容变更，建议重启应用或手动刷新
					statusLabel.SetText("上次同步状态: 下载成功")
					timeLabel.SetText("上次同步时间: " + myApp.Preferences().String("last_sync_time"))
					dialog.ShowInformation("同步成功", "云端数据已拉取。建议重新启动应用以加载最新规则和记录。", myWindow)

					// 尝试自动刷新
					if refreshRecordTable != nil {
						refreshRecordTable()
					}
					// 重新初始化规则和快捷录入
					InitRules()
					InitQuickEntries()
				}
			}
		}, myWindow)
	})

	configForm := widget.NewForm(
		widget.NewFormItem("SecretID", secretIDEntry),
		widget.NewFormItem("SecretKey", secretKeyEntry),
		widget.NewFormItem("存储桶 URL", bucketURLEntry),
	)

	return container.NewVBox(
		widget.NewLabelWithStyle("☁️ 腾讯云 COS 同步设置", fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
		widget.NewSeparator(),
		container.NewPadded(configForm),
		container.NewCenter(saveBtn),
		widget.NewSeparator(),
		widget.NewLabelWithStyle("🔄 同步操作", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		statusLabel,
		timeLabel,
		container.NewGridWithColumns(2, uploadBtn, downloadBtn),
		widget.NewSeparator(),
		widget.NewLabelWithStyle("💡 提示", fyne.TextAlignLeading, fyne.TextStyle{Italic: true}),
		widget.NewLabel("1. 存储桶需手动开启公有读私有写或完全私有（推荐）。"),
		widget.NewLabel("2. 每次切换设备前，请确保在旧设备点击'上传'，新设备点击'下载'。"),
	)
}
