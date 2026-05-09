package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

func fetch(url, token string) ([]byte, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("accept", "application/json")
	req.Header.Set("x-chatworktoken", token)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("status: %d", resp.StatusCode)
	}
	return io.ReadAll(resp.Body)
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Print("トークンを入力: ")
	scanner.Scan()
	token := strings.TrimSpace(scanner.Text())

	fmt.Print("ルームIDを入力: ")
	scanner.Scan()
	roomID := strings.TrimSpace(scanner.Text())

	if token == "" || roomID == "" {
		fmt.Println("トークンとルームIDは必須です")
		return
	}

	fmt.Println("取得中...")

	var wg sync.WaitGroup
	var roomBytes, msgsBytes []byte
	var errRoom, errMsgs error

	wg.Add(2)
	go func() {
		defer wg.Done()
		roomBytes, errRoom = fetch("https://api.chatwork.com/v2/rooms/"+roomID, token)
	}()
	go func() {
		defer wg.Done()
		msgsBytes, errMsgs = fetch(fmt.Sprintf("https://api.chatwork.com/v2/rooms/%s/messages?force=1", roomID), token)
	}()
	wg.Wait()

	if errRoom != nil || errMsgs != nil {
		fmt.Printf("APIエラー - Room: %v, Messages: %v\n", errRoom, errMsgs)
		return
	}

	var room map[string]any
	json.Unmarshal(roomBytes, &room)

	roomName := "unknown"
	if name, ok := room["name"].(string); ok {
		roomName = strings.ReplaceAll(name, "/", "_")
	}

	var msgs []map[string]any
	json.Unmarshal(msgsBytes, &msgs)

	if len(msgs) == 0 {
		fmt.Println("メッセージがありませんでした")
		return
	}

	jst := time.FixedZone("JST", 9*60*60)
	startUnix := int64(msgs[0]["send_time"].(float64))
	endUnix := int64(msgs[len(msgs)-1]["send_time"].(float64))

	format := "2006年01月02日1504"
	startStr := time.Unix(startUnix, 0).In(jst).Format(format)
	endStr := time.Unix(endUnix, 0).In(jst).Format(format)

	filename := fmt.Sprintf("chatwork_%s_%s_%s-%s.json", roomID, roomName, startStr, endStr)

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	enc.Encode(msgs)

	if err := os.WriteFile(filename, buf.Bytes(), 0644); err != nil {
		fmt.Println("保存エラー:", err)
		return
	}

	fmt.Println("保存完了:", filename)
}
