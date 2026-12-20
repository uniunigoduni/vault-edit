package runtime

type ReleaseNote struct {
	Version string   `json:"version"`
	Date    string   `json:"date"`
	Changes []string `json:"changes"`
}

var Changelog = []ReleaseNote{
	{
		Version: "0.8.10",
		Date:    "2026-12-21",
		Changes: []string{
			"サーバー CPU 温度表示を Raspberry Pi 環境限定とし、対象外環境では初回確認後にポーリングを自動停止するようにしました。",
			"診断ログのフォールバック出力先や README の表記を標準エラー出力ベースへ整え、MIT ライセンス（LICENSE）を追加しました。",
			"テスト動作確認モード（--test）のダミー Vault 内のパス表記を整理し、Service Worker キャッシュ世代を v44 に更新しました。",
		},
	},
	{
		Version: "0.8.9",
		Date:    "2026-12-21",
		Changes: []string{
			"テスト動作確認モード（--test）のダミー Vault（全 100 本）の内容を刷新し、ささやかなイースターエッグを仕込みました。",
		},
	},
	{
		Version: "0.8.8",
		Date:    "2026-12-21",
		Changes: []string{
			"ブラウザの「戻る」操作で前の画面（エクスプローラー／サブフォルダ／Instant Diary）へ戻れるようにし、GUI の「戻る」操作とも履歴を同期しました。",
			"エディタに未保存の変更がある状態でブラウザの「戻る」を押した際も、GUI の「戻る」と同じ未保存確認ダイアログを表示するようにしました。",
			"スマホ表示時にエディタやサブフォルダから戻る際（GUI 戻る・ブラウザ戻る共通）、Instant Diary や各フォルダの直前のスクロール位置を保持・復元するようにしました。",
			"テスト動作確認モード（--test）のダミー Vault を 100 本の Markdown（Instant Diary 60 本＋各フォルダ 40 本）へ拡充し、デフォルトで Instant Diary を有効化しました。",
			"Service Worker のキャッシュ世代を v43 に更新し、ナビゲーションとスクロール保持の自動テストを追加しました。",
		},
	},
	{
		Version: "0.8.7",
		Date:    "2026-12-08",
		Changes: []string{
			"Google Drive の changes.list を同期ゲートとした WAL-Synced Vault 索引を導入し、API エラーを隠さずに一覧・日記・競合確認を 1 往復へ高速化しました。",
			"Instant Diary のローカルキャッシュ層とバックグラウンド更新を廃止し、常に Drive の最新状態とエラーを正直に反映するようにしました。",
			"/api/save にドラフト削除と最新一覧返却を統合し、保存時の通信往復を大幅に削減しました。",
			"ファイル切替時に CodeMirror インスタンスとエディタ DOM を再利用し、画面切替を軽量化しました。",
			"ファイル本文取得（メタデータ＋本文）の並列化、Drive 用 HTTP/2 接続プール調整、Web 配信の gzip 圧縮を追加しました。",
		},
	},
	{
		Version: "0.8.6",
		Date:    "2026-11-18",
		Changes: []string{
			"Web UIの初回表示、Explorer、Instant Diary、Markdown本文の読み込み時に、画面構成に沿ったスケルトンスクリーンを表示するようにしました。",
			"ログインパスワードが違うときに入力欄の下へエラーを表示し、再入力で解除できるようにしました。ログイン中の二重送信も防ぎます。",
			"Markdown保存中の連続操作を防ぎ、リクエスト再送時にも二重作成しないようにしました。保存した日記は一覧にすぐ反映されます。",
			"本番環境で先行利用していた診断ログ、相関ID、ログの保存・エクスポート機能をソースコードへ統合しました。",
			"PWAキャッシュを更新し、読み込み状態と保存処理の自動テストを追加しました。",
		},
	},
	{
		Version: "0.8.5",
		Date:    "2026-10-05",
		Changes: []string{
			"Galaxy/Samsung Internetでホーム画面追加した際にURLバーなしのstandalone起動として認識されやすいよう、実績のあるNAS-PHOTOと同じmanifest.webmanifest構成へ揃えました。",
			"Web App Manifestはorientationを指定せず、端末の画面回転ロックに従う挙動を維持します。",
			"PWA用静的ファイルをno-storeで配信し、Service Worker登録をHTMLからも直接行うようにしました。",
		},
	},
	{
		Version: "0.8.4",
		Date:    "2026-10-05",
		Changes: []string{
			"Androidのインストール済みPWAでOSの画面回転ロックを無視しないよう、Web App Manifestのorientation指定を削除しました。",
			"変更済みManifestを確実に再取得できるよう、Manifest URLとService Workerのキャッシュ世代を更新しました。",
		},
	},
	{
		Version: "0.8.3",
		Date:    "2026-08-15",
		Changes: []string{
			"Web UI のタイトル欄でIME変換確定以外のEnterを押すと、本文エディタへフォーカスを移すようにしました。",
			"ファイルの保存時とエディタ終了時に、Instant Diary の一覧をサーバーキャッシュを介さず即時更新するようにしました。",
			"保存ボタンでエディタを閉じずに編集を継続できるようにし、保存した内容とファイル情報を次の競合検知の基準として扱うようにしました。",
		},
	},
	{
		Version: "0.8.2",
		Date:    "2026-08-14",
		Changes: []string{
			"PWAとブラウザが新しいアプリアイコンを確実に取得できるよう、アイコンの参照ファイル名を更新し、Service Workerのキャッシュを刷新しました。",
		},
	},
	{
		Version: "0.8.1",
		Date:    "2026-08-14",
		Changes: []string{
			"Web UI のアプリアイコンを、フォルダと文書をモチーフにした新しいデザインへ刷新しました。",
		},
	},
	{
		Version: "0.8.0",
		Date:    "2026-08-14",
		Changes: []string{
			"Web UI の内蔵テーマに、実用性と配色方針の異なるダーク10種類・ライト8種類を追加し、合計70種類に増やしました。",
			"フォント設定を独立したウィンドウへ移し、システムフォントと20種類の同梱フォントを、上から順に優先するフォールバックリストとして設定できるようにしました。",
			"フォントはドラッグまたは上下ボタンで並べ替えられ、Shiftを押しながら上下ボタンをクリックすると、スクロール位置を保ったまま先頭または末尾へ移動できます。",
			"Noto Sans Mono、しっぽり明朝、Noto Sans/Serif JP、Zenシリーズ、KHドットフォントをWOFF2形式で同梱し、クライアントが外部サイトからフォントを取得しない構成にしました。",
		},
	},
	{
		Version: "0.7.3",
		Date:    "2026-08-14",
		Changes: []string{
			"Instant Diary の一覧で、同じ日の日記間を細い破線、日付が変わる箇所を通常の実線で表示するようにしました。",
			"Web UI でファイルを編集中でも、エディタを閉じずにExplorerのフォルダ移動やフォルダ作成、Instant Diary一覧との切り替えができるようにしました。別のMarkdownを開く場合は、これまでどおり未保存の変更を確認します。",
			"編集中のファイル自身の復旧用ドラフトはExplorerの未保存通知から除外し、ほかのドラフトだけを通知するようにしました。",
			"Instant Diary で「今日の日記を作成」したあと、作成した日記を開いたまま一覧を最新の状態へ更新するようにしました。",
		},
	},
	{
		Version: "0.7.2",
		Date:    "2026-07-05",
		Changes: []string{
			"Instant Diary の一覧を開くとき、前回取得した一覧をまず表示し、裏側で最新の一覧を取得し直すようにしました。日記が増えて読み込みが遅くなっても、開いた直後から一覧を操作できます。",
		},
	},
	{
		Version: "0.7.1",
		Date:    "2026-07-01",
		Changes: []string{
			"Instant Diary のルートフォルダ設定に「参照...」ボタンを追加し、vault内のフォルダをGUIで参照して選べるようにしました。",
			"ルートフォルダに「.」を指定すると、vaultのルートフォルダ自体を日記の保存先にできるようにしました。",
		},
	},
	{
		Version: "0.7.0",
		Date:    "2026-07-01",
		Changes: []string{
			"設定に「📔 Instant Diary」機能を追加しました。初期状態では無効です。",
			"有効にすると、diary/YYYY-MM/YYYY-MM-DD.md 形式で今日の日記を自動作成し、古い年のフォルダを自動的にまとめます。",
			"有効化した直後にも今日の日記をすぐ作成し、Explorerのmd一覧下に一度だけ通知を表示するようにしました。通知から直接編集画面を開けます。",
			"トップバーのアイコンから、日付ごとに区切られた日記一覧ビューを開き、「今日の日記を作成」やテンプレートファイルの指定ができるようにしました。",
		},
	},
	{
		Version: "0.6.0",
		Date:    "2026-06-25",
		Changes: []string{
			"Web UI の内蔵テーマを52種類に増やしました。",
			"OKLCH の固定明度パレットで設計したテーマ5種（Lumen Dark/Light, Verdant Lumen, Sandstone Lumen, Iris Lumen）を追加しました。",
			"Synthwave '84・Cyberpunk・Rosé Pine・Kanagawa・Everforest Dark・Iceberg Light・Lavender Light・Mint Cream・Mocha Coffee・Crimson Noir を追加しました。",
			"#FFFFFF と #000000 の、背景はそのままに線と文字を少し和らげた Soft 版を追加しました。",
		},
	},
	{
		Version: "0.5.0",
		Date:    "2026-06-25",
		Changes: []string{
			"変更履歴ウィンドウの左上にサーバーの現在の CPU 温度を表示するようにしました。",
			"温度はウィンドウを開いている間だけ1秒ごとに取得し、取得できない環境では表示を隠します。",
		},
	},
	{
		Version: "0.4.0",
		Date:    "2026-06-13",
		Changes: []string{
			"Web UI と CLI/TUI に英語表示を追加しました。",
			"設定の Language から言語を選び、選択した言語をサーバー側の web_settings.json に保存するようにしました。",
			"CLI/TUI の初回起動時に Language を選べるようにし、タイトルメニューにも Language を追加しました。",
		},
	},
	{
		Version: "0.3.1",
		Date:    "2026-06-13",
		Changes: []string{
			"Web UI の左カラムを狭めた時に、操作行を短い表示へ切り替えるようにしました。",
			"狭い左カラムでは LAN 表示を隠し、ステータス文と Markdown ファイル名を1行でクリップするようにしました。",
		},
	},
	{
		Version: "0.3.0",
		Date:    "2026-06-13",
		Changes: []string{
			"Web UI の内蔵テーマを35種類に増やしました。",
			"ターミナル風、こなれた白黒、和色、紙・陶器・植物・夜色系など、既存テーマと違う質感のテーマを追加しました。",
		},
	},
	{
		Version: "0.2.1",
		Date:    "2026-06-13",
		Changes: []string{
			"Web UI エディタの末尾にスクロール余白を追加し、長い文章の下端を画面中央付近で編集できるようにしました。",
		},
	},
	{
		Version: "0.2.0",
		Date:    "2026-06-13",
		Changes: []string{
			"Web UI のエディタを CodeMirror 6 に置き換え、重ね合わせなしで Markdown の色分けを行うようにしました。",
			"長い日本語行の折り返し、カーソル位置、選択範囲が同じエディタ内で揃うようにしました。",
			"タイトル横のバージョン表示をクリックすると変更一覧を見られるようにしました。",
			"Web UI のテーマ選択、未保存変更の確認、OAuth 再認証案内、デスクトップ幅での左カラム調整を整えました。",
		},
	},
	{
		Version: "0.1.0",
		Date:    "2026-06-05",
		Changes: []string{
			"Google Drive 上の Obsidian vault にある Markdown ファイルを CLI と Web UI から編集できる初期版です。",
		},
	},
}
