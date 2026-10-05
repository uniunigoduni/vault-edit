package setup

import (
	"fmt"
	"html"

	"vaultedit/internal/i18n"
)

const (
	CloudConsoleURL     = "https://console.cloud.google.com/"
	DriveAPIURL         = "https://console.cloud.google.com/apis/library/drive.googleapis.com"
	OAuthOverviewURL    = "https://console.cloud.google.com/auth/overview"
	OAuthClientsURL     = "https://console.cloud.google.com/auth/clients"
	OAuthDesktopDocsURL = "https://developers.google.com/identity/protocols/oauth2/native-app"
)

func Plain(oauthClientPath, language string) string {
	if i18n.IsEnglish(language) {
		return fmt.Sprintf(`First setup: Google OAuth client JSON is required.

1. Open Google Cloud Console
   %s

2. Create a project, or select an existing project

3. Enable the Google Drive API
   %s

4. Configure the OAuth consent screen
   %s
   - For personal use, External is OK for User type.
   - If Publishing status is Testing, add your Google account to Test users.
   - vault-edit uses Google Drive access because it edits an existing vault.

5. Create an OAuth client
   %s
   - Choose Create client / OAuth client ID.
   - Choose Desktop app for Application type.
   - After creation, click Download JSON.

6. Put the downloaded JSON here
   %s
   - Rename it to oauth_client.json.
   - Deleting the vault-edit_data folder resets this setup too.

7. After placing the file, press Enter to check again.

Reference: official Desktop app OAuth docs
%s

When authenticating from another device through the Web UI, keep using a Desktop app OAuth client JSON.
If Google redirects to a 127.0.0.1 error page, paste that address-bar URL into the Web UI to complete authentication.
Google Device flow is not used because it does not support the full Drive scope needed to edit an existing vault.`,
			CloudConsoleURL,
			DriveAPIURL,
			OAuthOverviewURL,
			OAuthClientsURL,
			oauthClientPath,
			OAuthDesktopDocsURL,
		)
	}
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

func HTML(oauthClientPath, language string) string {
	if i18n.IsEnglish(language) {
		return fmt.Sprintf(`<h1>Google OAuth setup</h1>
<p>vault-edit needs a Desktop app OAuth client JSON to edit your Google Drive vault.</p>
<ol>
  <li>Create or select a project in <a href="%s" target="_blank" rel="noreferrer">Google Cloud Console</a>.</li>
  <li>Enable the <a href="%s" target="_blank" rel="noreferrer">Google Drive API</a>.</li>
  <li>Configure the <a href="%s" target="_blank" rel="noreferrer">OAuth consent screen</a>. If you keep it in Testing, add your Google account to Test users.</li>
  <li>Create an OAuth client ID in <a href="%s" target="_blank" rel="noreferrer">OAuth clients</a>, and choose Desktop app for Application type.</li>
  <li>After creation, click Download JSON and put it here as <code>oauth_client.json</code>.</li>
</ol>
<code>%s</code>
<p>To redo setup, delete the <code>vault-edit_data</code> folder next to the executable.</p>
<p>When authenticating from another device through the Web UI, keep using a Desktop app OAuth client JSON. If Google redirects to a <code>127.0.0.1</code> error page, paste that address-bar URL into the Web UI to complete authentication.</p>
<p>Google Device flow is not used because it does not support the full Drive scope needed to edit an existing vault.</p>
<p>Reference: <a href="%s" target="_blank" rel="noreferrer">OAuth 2.0 for iOS &amp; Desktop Apps</a></p>`,
			CloudConsoleURL,
			DriveAPIURL,
			OAuthOverviewURL,
			OAuthClientsURL,
			html.EscapeString(oauthClientPath),
			OAuthDesktopDocsURL,
		)
	}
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

func SSHForwardHint(port int, language string) string {
	if port <= 0 {
		return ""
	}
	if i18n.IsEnglish(language) {
		return fmt.Sprintf(`SSH environment:
  Open another terminal on your PC and forward the port like this.
  ssh -L %d:127.0.0.1:%d <user>@<host>

  Then open the authentication URL in your local browser.`, port, port)
	}
	return fmt.Sprintf(`SSH環境の場合:
  手元のPCで別ターミナルを開き、次のようにポートフォワードします。
  ssh -L %d:127.0.0.1:%d <user>@<host>

  その後、手元のブラウザで認証URLを開いてください。`, port, port)
}

func CLIAuthHint(webURL, authURLFile string, port int, language string) string {
	if i18n.IsEnglish(language) {
		webUILine := "  No LAN URL was detected. Use the copy URL shown in the CLI."
		if webURL != "" {
			webUILine = "  " + webURL
		}
		return fmt.Sprintf(`Opening authentication from the Web UI is recommended.
%s

The long URL shown in this CLI may be cut off when clicked in some terminals.
The same URL is also saved to this file for manual copy.
  %s

%s`, webUILine, authURLFile, SSHForwardHint(port, language))
	}
	webUILine := "  LAN用URLを検出できませんでした。CLIに表示されたコピー用URLを使ってください。"
	if webURL != "" {
		webUILine = "  " + webURL
	}
	return fmt.Sprintf(`認証はWeb UIから開くのがおすすめです。
%s

CLI画面に表示される長いURLは、端末によってクリック時に途中で切れることがあります。
手動コピー用に同じURLを次のファイルにも保存しています。
  %s

%s`, webUILine, authURLFile, SSHForwardHint(port, language))
}
