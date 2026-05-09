# get100cw

Chatworkの指定ルームからメッセージを100件取得する対話型コマンドラインツールです。

---


## インストール

PowerShellで下記コマンドを実行するだけで導入できます（管理者権限不要）。

```
powershell -ep bypass -c "irm https://raw.githubusercontent.com/ritarm-sr/get100cw/main/install.ps1 | iex"
```

インストール後は `get100cw` または `gcw` でどこからでも呼び出せます。

---

## 使い方

powershellで、

```powershell
get100cw
```

と入力して実行してください。

---

## 実行例・仕様

実行すると、コンソール上でAPIトークンとルームIDの入力が求められます。

### サンプル

```text
get100cw
トークンを入力: <Chatwork APIトークン>
ルームIDを入力: <ルームID>
取得中...
保存完了: 12345678_プロジェクトA_2023年01月01日0900-2023年01月31日1830.json
```


## 出力形式

カレントディレクトリに、以下の命名規則でJSONファイルが出力されます。時間はすべて日本標準時（JST）です。

`{ルームID}_{ルーム名}_{開始_YYYY年MM月DD日HHMM}-{終了_YYYY年MM月DD日HHMM}.json`

---

## ライセンス

MIT License