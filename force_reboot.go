package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"time"
)

const delaySeconds = 10

// listenForInput 是一個 Goroutine，負責在背景監聽使用者輸入。
// 只要使用者輸入任何內容並按下 Enter，就向 channel 發送訊號。
func listenForInput(cancelCh chan<- bool) {
	// 創建一個讀取器，用於從標準輸入讀取一行（直到換行符）
	reader := bufio.NewReader(os.Stdin)

	// 這裡會阻塞，直到使用者輸入任何內容並按下 Enter
	_, _ = reader.ReadString('\n')

	// 如果讀取成功，則發送取消訊號
	cancelCh <- true
}

func main() {
	fmt.Printf("警告：電腦將在 %d 秒後強制重新啟動。\n", delaySeconds)
	fmt.Println("在倒數期間，請輸入任意內容並按下 **Enter** 即可取消。")
	fmt.Println("=====================================================")

	// 1. 排程重啟命令：將重啟排程到 10 秒後執行
	// 命令: shutdown /r /f /t 10
	cmdReboot := exec.Command("shutdown", "/r", "/f", "/t", fmt.Sprint(delaySeconds))

	// 使用 Start() 讓指令在背景執行，程式可以繼續運行
	if err := cmdReboot.Start(); err != nil {
		fmt.Printf("排程 shutdown 指令失敗: %v\n", err)
		return
	}

	// 2. 啟動 Goroutine 監聽取消輸入
	cancelCh := make(chan bool)
	go listenForInput(cancelCh)

	// 3. 執行倒數計時顯示與等待取消訊號
	timer := time.NewTimer(time.Duration(delaySeconds) * time.Second)

	for i := delaySeconds; i > 0; i-- {
		// 在每次迴圈開始前，檢查是否有取消訊號
		select {
		case <-cancelCh:
			// 接收到取消訊號，執行 abort (shutdown /a)
			cmdAbort := exec.Command("shutdown", "/a")
			abortErr := cmdAbort.Run()

			if abortErr != nil {
				// 有時取消操作可能會失敗，提示使用者
				fmt.Printf("\n執行取消指令 (shutdown /a) 失敗: %v\n", abortErr)
				fmt.Println("電腦仍有可能繼續重啟程序，請手動檢查。")
			} else {
				fmt.Println("\n✅ 重新啟動已取消。程式結束。")
			}

			// 終止計時器並退出程式
			timer.Stop()
			return
		default:
			// 沒有取消訊號，繼續倒數
		}

		// 輸出倒數訊息，\r (Carriage Return) 讓訊息在同一行更新
		fmt.Printf("電腦將在 %d 秒後重啟... (輸入並按 Enter 取消)\r", i)
		time.Sleep(1 * time.Second)
	}

	// 4. 等待最後一刻或計時結束
	select {
	case <-cancelCh:
		// 在最後一秒內被取消
		cmdAbort := exec.Command("shutdown", "/a")
		abortErr := cmdAbort.Run()

		if abortErr != nil {
			fmt.Printf("\n執行取消指令 (shutdown /a) 失敗: %v\n", abortErr)
			fmt.Println("電腦仍有可能繼續重啟程序。")
		} else {
			fmt.Println("\n✅ 重新啟動已取消。程式結束。")
		}
		return
	case <-timer.C:
		// 10 秒時間到。
		// 由於 shutdown /r /f /t 10 已排程，此時它會接管並執行重啟。
		fmt.Println("\n倒數結束。電腦將在短時間內重啟。")
		return
	}
}
