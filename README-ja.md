# vault-edit

vault-edit は、Google Drive 上にある Obsidian vault の Markdown ファイルを、CLI と Web UI の両方から編集するための小さなツールです。

Google Drive のフォルダを毎回読み直し、現在の内容を見ながらフォルダ移動、Markdown ファイル作成、Markdown 編集、フォルダ作成を行います。Obsidian vault の自動探索はせず、初回設定時にユーザーが Google Drive のフォルダ一覧から vault root を選択します。

## 主な機能

- `vault-edit` コマンドは `--test`（[テスト動作確認モード](#テスト動作確認モード)用）以外のオプションなしで起動します。
- CLI 起動時に Web UI も同時に起動します。
- Web UI はローカルネットワーク用URLだけを表示します。
- Web UI は `18231` 番ポートを優先して使い、使用中なら `18232` から `18280` まで順に試します。
- Web UI にはログインパスワードがあります。パスワードは `vault-edit_data/web_password.txt` に保存されます。
- PWA 用の manifest と service worker を同梱しています。
- 生成ファイルはすべて実行ファイル横の `vault-edit_data/` に置きます。
- 編集対象は `.md` ファイルです。非 Markdown ファイルは一覧には出ますが、選択しても編集しません。

## テスト動作確認モード

```powershell
.\dist\vault-edit.exe --test
```

`--test` を付けて起動すると、実際の Google Drive にも自分の `vault-edit_data/` にも一切触れない、動作確認専用のモードで起動します。

- データはすべて実行ファイル横の `vault-edit_data_test/` に保存されます。通常の `vault-edit_data/` とは完全に別のフォルダで、引数なしの通常起動ではこのフォルダを一切読み書きしません。
- 初回起動時にダミーのストレージフォルダ（サンプルの Markdown ファイルや非 Markdown ファイルを含む）を自動作成します。このダミーフォルダは、実際の Google Drive クライアントと同じインターフェースを実装したローカルファイルシステム版のダミーAPI経由で読み書きされるため、今後 Drive API 経由の新機能を追加しても、テストモード専用のモック追加なしにそのまま動作します。
- Google OAuth 認証は完全にスキップされます。ダミーの `oauth_client.json` / `token.json` を自動生成して、認証済みの状態のまま Explorer 画面から使い始められます。Google への通信は一切発生しません。
- ダミーフォルダはテストモード起動のたびに初期化されるわけではなく、前回の内容を引き継ぎます。再起動をまたいで編集が保存されるかも確認できます。最初からやり直したい場合は `vault-edit_data_test/` を削除してください。

## 同期について

同期はvault-editの最大の特徴です。よくあるサードパーティーの Google Drive 同期ツールを使いたくなくて作成したという経緯があります。

vault-edit は、Google Drive の内容をローカルに丸ごと同期するツールではありません。ローカルに vault のコピーを持たず、必要なタイミングで Google Drive API から現在の情報を取得します。

Explorer でフォルダを開くたびに、そのフォルダの内容を Google Drive から取得し直します。画面に表示されるフォルダ、Markdown ファイル、その他のファイルは、その時点で Drive から返された一覧を分類して並べたものです。Explorer に戻ったときや、保存後にも一覧を取得し直します。

既存の Markdown ファイルを開くときは、その時点のファイル内容とメタデータを Google Drive から取得します。編集開始時のファイル ID、ファイル名、更新時刻、チェックサムなどをスナップショットとして保持し、保存時の衝突検出に使います。

既存ファイルを保存するときは、保存前にもう一度 Google Drive のメタデータと同じフォルダ内のファイル一覧を取得します。編集開始後に元ファイルが削除されていた場合、別端末で更新されていた場合、または同じ名前の別ファイルが存在する場合は、元ファイルを上書きしません。その代わり、現在の編集内容を同じフォルダに別名で新規保存します。

別名は `name.md`、`name (2).md`、`name (3).md` のように、最小の空き番号を付けます。新規 Markdown ファイルやフォルダを作成するときも、同名がある場合は同じルールで名前をずらします。

この方式では、完全なリアルタイム同期やマージは行いません。衝突が起きたときは片方を勝手に捨てず、両方を Drive 上に残すことを優先します。必要な整理やマージは、保存後にユーザーが内容を確認して行います。

## データフォルダ

実行ファイルの横に `vault-edit_data/` が作られます。

このフォルダには次のようなファイルが入ります。

- `oauth_client.json`: Google Cloud からダウンロードした OAuth client JSON
- `token.json`: OAuth の refresh token
- `config.json`: 選択した vault root
- `web_settings.json`: 選択したテーマや言語などの設定
- `web_password.txt`: Web UI ログインパスワード
- `web_port.json`: 起動中の Web UI URL 情報
- `auth_url.txt`: OAuth 認証用 URL

`vault-edit_data/` を削除すると、認証、vault 設定、Web UI パスワードなどのローカル生成物をまとめて初期化できます。実行ファイル横に書き込めない場所から起動した場合はエラーになります。

## ビルド

Go 1.23 以降が必要です。Web UI エディタの bundle を作り直す場合は Node.js と npm も必要です。

```powershell
npm install
npm run build:web
go build -o dist\vault-edit.exe .\cmd\vaultedit
```

Linux/macOS では次のようにビルドできます。

```sh
npm install
npm run build:web
go build -o dist/vault-edit ./cmd/vaultedit
```

## 起動

```powershell
.\dist\vault-edit.exe
```

コマンドラインオプションは `--test`（[テスト動作確認モード](#テスト動作確認モード)）以外ありません。それ以外の引数を付けて起動すると終了します。

起動すると CLI 画面の上部に Web UI の URL と、Web UI ログインパスワードの保存場所が表示されます。

systemd などTTYのない環境で起動した場合は、CLI/TUIを開かず、Web UIだけを起動して常駐します。この場合も Web UI URL とログインパスワードの保存場所は標準出力に表示され、`journalctl -u vault-edit` などで確認できます。

## 初回セットアップ

以下は通常モード（テストモードではない起動）向けの手順です。初回起動時は Google OAuth client JSON が必要です。

1. Google Cloud Console を開きます。
   https://console.cloud.google.com/

2. プロジェクトを作成するか、既存のプロジェクトを選択します。

3. Google Drive API を有効にします。
   https://console.cloud.google.com/apis/library/drive.googleapis.com

4. OAuth 同意画面を設定します。
   https://console.cloud.google.com/auth/overview

   Testing のまま使う場合は、自分の Google アカウントを Test users に追加してください。

5. OAuth client ID を作成します。
   https://console.cloud.google.com/auth/clients

   Application type は `Desktop app` を選びます。作成後に JSON をダウンロードします。

6. ダウンロードした JSON を、実行ファイル横の次の場所へ置きます。

   ```text
   vault-edit_data/oauth_client.json
   ```

7. CLI または Web UI から OAuth 認証を開始します。

参考: Google の Desktop app OAuth 説明
https://developers.google.com/identity/protocols/oauth2/native-app

## OAuth 認証

OAuth 認証は Desktop app の loopback 方式です。認証開始時に、一時的な `127.0.0.1` の callback ポートが開きます。

CLI に表示された認証 URL が端末上で折り返されて壊れる場合があります。そのときは Web UI から OAuth を開始するか、`vault-edit_data/auth_url.txt` に保存された URL を使ってください。

同じ端末のブラウザで認証する場合は、Google 認証後に `127.0.0.1` の callback が自動で vault-edit に戻り、認証が完了します。

ローカルネットワーク内の別端末から Web UI を開いて認証する場合は、Web UI の OAuth 画面で認証ページを開きます。Google 認証後にブラウザが `127.0.0.1` のエラー画面になったら、そのアドレスバーの URL 全体を Web UI の入力欄に貼り付けて「認証を完了」を押してください。CLI 操作や SSH ポートフォワードなしで `token.json` を作成できます。

Google の Device flow は別端末認証に向いていますが、Google Drive では `drive.file` / `drive.appdata` などの限定スコープだけが対応対象です。vault-edit は既存 vault のフォルダ一覧取得と編集に full Drive scope が必要なため、現在の Desktop app OAuth client JSON を使い続けます。

SSH 先のマシンで vault-edit を動かしていて CLI だけで認証したい場合は、OAuth 開始時に表示される callback ポートを手元の PC に転送します。

```sh
ssh -L <port>:127.0.0.1:<port> <user>@<host>
```

初回 OAuth は、vault-edit を実行している端末のブラウザ、または上記の SSH ポートフォワード経由で行うのが安全です。認証が終わって `token.json` ができた後は、ローカルネットワーク内の別端末から Web UI を使えます。

## vault root の選択

認証後、Google Drive のフォルダ一覧から vault root を選択します。vault-edit は Obsidian vault を自動探索しません。

選択した vault root は `vault-edit_data/config.json` に保存されます。変更したい場合は、CLI のリセット、Web UI の Reset、または `vault-edit_data/` の削除で設定をやり直します。

## CLI の操作

基本操作は上下キーと Enter です。

- `Up` / `Down`: 項目を移動
- `Enter`: 選択した項目を開く、または実行
- `Right`: 「このフォルダにmdファイルを新規作成」へジャンプ
- `Left`: Explorer では未割り当て
- `Ctrl+C`: 終了

Explorer では、上から順に次の項目が表示されます。

1. 親フォルダへ戻る
2. このフォルダに子フォルダを新規作成
3. 子フォルダ
4. このフォルダにmdファイルを新規作成
5. `.md` ファイル
6. その他のファイル

ルートフォルダでは、表示は `現在のフォルダ：<フォルダ名>（ルートフォルダ）` になります。ルートフォルダで一番上の項目からさらに上へ移動すると、画面上部の `vault-edit` タイトルを選択できます。そこで Enter を押すとタイトルメニューが開きます。タイトルメニューには `Language`、OAuth 認証のリセット、ルートフォルダのリセットがあります。

対話可能な CLI の初回起動時は Language を選択します。選択した言語は `vault-edit_data/web_settings.json` に保存されます。

## エディタ

CLI のエディタでは、Markdown の見出し行だけを緑で表示します。CLI では長い行を画面幅に合わせて折り返して表示します。Web UI のエディタはローカル同梱の CodeMirror 6 を使い、別枠のプレビューなしで Markdown の色分け、カーソル位置、選択範囲、折り返しを同じ編集面で扱います。

1 行目より上へ移動すると、`保存` / `戻る` を選択できます。`戻る` を選ぶと `変更を破棄しますか？` という確認が出ます。

## Web UI

CLI 起動時に Web UI も起動します。CLI に表示される URL から開いてください。

- CLI に表示される LAN 用 URL

別端末からアクセスできない場合は、Windows ファイアウォールやルーターの設定で通信が止まっていないか確認してください。Web UI は LAN 内向けです。インターネットへ直接公開しないでください。

Web UI では次の操作ができます。

- フォルダ移動
- フォルダ作成
- Markdown ファイル新規作成
- Markdown ファイル編集
- 保存
- 破棄
- 35種類の内蔵テーマから選ぶテーマ変更（サーバー保存）
- `Language` 設定から選ぶ言語変更（サーバー保存）
- デスクトップ幅での左 Explorer カラム幅調整
- アプリタイトル横のバージョン表示から開く変更履歴
- OAuth 認証と vault 設定のリセット
- ログアウト

編集中に未保存の変更がある状態で別ファイルを開く、フォルダ移動する、戻る、ログアウト、リセットなどを行うと、Web UI は確認ダイアログを表示します。ダイアログでは `保存して終了`、`保存せず終了`、`キャンセル` を選べます。タブを閉じる、リロードする、ブラウザの戻るでページ自体を離れる場合は、ブラウザ標準の未保存確認が表示されます。

スマホ幅では Explorer と Editor が別画面になります。PC 幅では同じ画面内に並びます。

## Instant Diary

Instant Diary は、日々の日記ファイルを自動作成・自動整理する内蔵機能です。**初期状態では無効になっています。**

有効化と設定は、Web UI の設定メニュー（⚙）にある「📔 Instant Diary」から行います。

- **有効化**: 先頭のトグルをONにすると機能が動き始めます。OFFの間はティッカーも一切動かず、日記アイコンもトップバーに表示されません。
- **ルートフォルダ**: 日記を保存する基準フォルダです（デフォルト: `diary`）。
- **テンプレートファイル**: 新規作成時に読み込むテンプレートファイルの vault 相対パス（任意）。

有効化すると、vault-editのプロセスが動いている間、バックエンドが5分おきに次の処理を行います（Web UIのタブを開いていなくても動作します）。

- `ルートフォルダ/YYYY-MM/YYYY-MM-DD.md` の形式で、今日の日記がまだ無ければ自動作成します（テンプレートが設定されていればその内容を初期値にします）。
- 年が変わった古い `YYYY-MM` フォルダを `YYYY/YYYY-MM` へ自動的にまとめます。

有効化するとトップバーに📔アイコンが表示され、押すと日記一覧ビューが開きます。一覧では日付ごとに区切り線が入り、行をクリックすると既存の Explorer/Editor と同じ操作感でその日の日記を開けます。「今日の日記を作成」ボタンからは、既に当日分がある場合でも `YYYY-MM-DD (2).md` のように連番を付けて新規作成できます。

文字数集計や連続記録日数などの統計機能は、Google Drive上の全日記ファイルを毎回ダウンロードして集計する必要があり、日記が増えるとコストが大きくなるため、現時点では実装していません。

## 診断ログ（Web UI）

Web UI の設定メニュー（⚙）から **「診断ログを保存」**（ブラウザーのJSON）または **「サーバーログを保存」**（認証が必要なZIP）を選ぶと、フリーズの調査用ログを取得できます。両方のログはセッションID・操作ID・リクエストIDで照合できます。

- ブラウザー側は編集・ドラフト保存・API通信・画面遷移・ネットワークのオンライン状態・イベントループの遅延を記録します。表示中は15秒ごとにハートビートを残し、通信に失敗したログはローカルに保持して再送します。
- サーバー側はAPIの開始・終了・処理時間、ドラフトの書き込み待機、ディスク操作、ファイル保存の段階を構造化ログに記録します。JSONLは `vault-edit_data/diagnostics/` に保存し、ローテーション・最大7日間の保存を行います。同じ構造化イベントは標準エラー出力にも書き出されます（systemd 環境では journald で確認できます）。
- 診断ログにはMarkdown本文、ファイル名、Cookie、OAuthトークン、リクエストボディを含めません。内容の長さや処理時間などのメタデータのみが対象です。
- ログ取得機能自体はドラフト保存の順序や再試行の挙動を変更しません。フリーズの原因を確定するまでは、保存ロジックの修正と切り分けて運用できます。

ブラウザーのログは直近450イベントまで保持されます。通信できない間のイベントは容量上限に達すると古い順に削除されます。サーバーの診断ログは通常のWeb UIログインが必要で、ログファイル以外はダウンロードできません。

## PWA

Web UI は PWA 用の manifest と service worker を含んでいます。

ブラウザが許可している場合、Web UI を開いた状態で「アプリをインストール」「ホーム画面に追加」などからインストールできます。ただし、`localhost` 以外の HTTP では service worker や PWA インストールが制限されるブラウザがあります。LAN 端末で PWA として使いたい場合は、ブラウザ側の制限に注意してください。

## 非対応

- ファイル削除
- フォルダ削除
- 非 Markdown ファイルの編集
- Google Drive 外のローカルフォルダ編集
- インターネット公開用の Web UI 認証

## テスト

```sh
go test ./...
```

主に次の挙動をテストしています。

- Google Drive query の生成
- フォルダとファイルの分類
- Explorer の項目順
- 右キージャンプ
- 競合時の別名生成
- フォルダ作成時の別名生成
- 設定ディレクトリ解決
