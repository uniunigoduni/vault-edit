package setup

import (
	"fmt"
	"html"
)

const (
	CloudConsoleURL     = "https://console.cloud.google.com/"
	DriveAPIURL         = "https://console.cloud.google.com/apis/library/drive.googleapis.com"
	OAuthOverviewURL    = "https://console.cloud.google.com/auth/overview"
	OAuthClientsURL     = "https://console.cloud.google.com/auth/clients"
	OAuthDesktopDocsURL = "https://developers.google.com/identity/protocols/oauth2/native-app"
)

func Plain(oauthClientPath string) string {
	return fmt.Sprintf(`初回セットアップ: Google OAuth client JSON が必要です。

1. Google Cloud Consoleを開く
   %s

2. プロジェクトを作成、または既存プロジェクトを選択する

3. Google Drive APIを有効にする
   %s

4. OAuth同意画面を設定する
   %s
   - 個人利用ならUser typeはExternalでOKです。
   - Publishing statusがTestingのままなら、自分のGoogleアカウントをTest usersに追加してください。
   - 既存vaultを扱うため、Google Driveへのアクセス権限を使います。

5. OAuthクライアントを作成する
   %s
   - Create client / OAuth client ID を選びます。
   - Application type は Desktop app を選びます。
   - 作成後、Download JSON を押します。

6. ダウンロードしたJSONを次の場所に置く
   %s
   - ファイル名は oauth_client.json にしてください。
   - vault-edit_data フォルダを削除すれば、この設定もまとめて初期化できます。

7. 配置後、Enterを押して再チェックします。

参考: Desktop app OAuthの公式説明
%s

別端末のWeb UIから認証する場合も、OAuth client JSONはDesktop app用のままで使います。
Google認証後にブラウザが127.0.0.1のエラー画面になったら、そのURLをWeb UIへ貼り付けて認証を完了できます。
GoogleのDevice flowはDriveの既存vault全体を扱うために必要なfull Drive scopeに対応していないため使いません。`,
		CloudConsoleURL,
		DriveAPIURL,
		OAuthOverviewURL,
		OAuthClientsURL,
		oauthClientPath,
		OAuthDesktopDocsURL,
	)
}

func HTML(oauthClientPath string) string {
	return fmt.Sprintf(`<h1>Google OAuth setup</h1>
<p>Google Drive上のvaultを扱うため、Desktop app用のOAuth client JSONが必要です。</p>
<ol>
  <li><a href="%s" target="_blank" rel="noreferrer">Google Cloud Console</a>でプロジェクトを作成、または選択します。</li>
  <li><a href="%s" target="_blank" rel="noreferrer">Google Drive API</a>を有効にします。</li>
  <li><a href="%s" target="_blank" rel="noreferrer">OAuth同意画面</a>を設定します。Testingのまま使う場合は、自分のGoogleアカウントをTest usersに追加してください。</li>
  <li><a href="%s" target="_blank" rel="noreferrer">OAuth clients</a>でOAuth client IDを作成し、Application typeにDesktop appを選びます。</li>
  <li>作成後にDownload JSONを押し、次の場所へ <code>oauth_client.json</code> という名前で置きます。</li>
</ol>
<code>%s</code>
<p>設定をやり直したい場合は、実行ファイル横の <code>vault-edit_data</code> フォルダを削除してください。</p>
<p>別端末のWeb UIから認証する場合も、OAuth client JSONはDesktop app用のままで使います。Google認証後にブラウザが <code>127.0.0.1</code> のエラー画面になったら、そのURLをWeb UIへ貼り付けて認証を完了できます。</p>
<p>GoogleのDevice flowはDriveの既存vault全体を扱うために必要なfull Drive scopeに対応していないため使いません。</p>
<p>参考: <a href="%s" target="_blank" rel="noreferrer">OAuth 2.0 for iOS &amp; Desktop Apps</a></p>`,
		CloudConsoleURL,
		DriveAPIURL,
		OAuthOverviewURL,
		OAuthClientsURL,
		html.EscapeString(oauthClientPath),
		OAuthDesktopDocsURL,
	)
}

func SSHForwardHint(port int) string {
	if port <= 0 {
		return ""
	}
	return fmt.Sprintf(`SSH環境の場合:
  手元のPCで別ターミナルを開き、次のようにポートフォワードします。
  ssh -L %d:127.0.0.1:%d <user>@<host>

  その後、手元のブラウザで認証URLを開いてください。`, port, port)
}

func CLIAuthHint(webURL, authURLFile string, port int) string {
	webUILine := "  LAN用URLを検出できませんでした。CLIに表示されたコピー用URLを使ってください。"
	if webURL != "" {
		webUILine = "  " + webURL
	}
	return fmt.Sprintf(`認証はWeb UIから開くのがおすすめです。
%s

CLI画面に表示される長いURLは、端末によってクリック時に途中で切れることがあります。
手動コピー用に同じURLを次のファイルにも保存しています。
  %s

%s`, webUILine, authURLFile, SSHForwardHint(port))
}
