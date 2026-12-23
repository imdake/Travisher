package i18n

// MenuText 是原生菜单栏文案。
type MenuText struct {
	File, Edit, View, Window, Help                        string
	About, Settings, Services                             string
	Hide, HideOthers, ShowAll, Quit                       string
	Open, Close                                           string
	Undo, Redo, Cut, Copy, Paste, PasteMatch, Delete, All string
	Home, Queue                                           string
	ActualSize, ZoomIn, ZoomOut, Fullscreen               string
	Minimize, Zoom, Front                                 string
	Usage                                                 string
	Transcode, Compress, Trim, Merge, Audio, Subtitle     string
	Image, Picture                                        string
	Info, Advanced, Filters, Import, Record               string
}

var menus = map[Locale]MenuText{
	ZhCN: {
		File: "文件", Edit: "编辑", View: "显示", Window: "窗口", Help: "帮助",
		About: "关于 Travisher", Settings: "设置…", Services: "服务",
		Hide: "隐藏 Travisher", HideOthers: "隐藏其他", ShowAll: "全部显示", Quit: "退出 Travisher",
		Open: "打开文件…", Close: "关闭窗口",
		Undo: "撤销", Redo: "重做", Cut: "剪切", Copy: "复制", Paste: "粘贴", PasteMatch: "粘贴并匹配样式", Delete: "删除", All: "全选",
		Home: "首页", Queue: "队列",
		ActualSize: "实际大小", ZoomIn: "放大", ZoomOut: "缩小", Fullscreen: "进入全屏幕",
		Minimize: "最小化", Zoom: "缩放", Front: "前置全部窗口",
		Usage:     "使用说明",
		Transcode: "转码", Compress: "压缩", Trim: "剪切", Merge: "合并", Audio: "音频", Subtitle: "字幕", Image: "图像", Picture: "画面",
		Info: "媒体信息", Advanced: "全部参数", Filters: "滤镜", Import: "导入命令", Record: "录制与推流",
	},
	ZhTW: {
		File: "檔案", Edit: "編輯", View: "顯示方式", Window: "視窗", Help: "輔助說明",
		About: "關於 Travisher", Settings: "設定…", Services: "服務",
		Hide: "隱藏 Travisher", HideOthers: "隱藏其他", ShowAll: "顯示全部", Quit: "結束 Travisher",
		Open: "打開檔案…", Close: "關閉視窗",
		Undo: "還原", Redo: "重做", Cut: "剪下", Copy: "拷貝", Paste: "貼上", PasteMatch: "貼上並符合樣式", Delete: "刪除", All: "全選",
		Home: "首頁", Queue: "佇列",
		ActualSize: "實際大小", ZoomIn: "放大", ZoomOut: "縮小", Fullscreen: "進入全螢幕",
		Minimize: "縮到最小", Zoom: "縮放", Front: "將所有視窗移到最前面",
		Usage:     "使用說明",
		Transcode: "轉碼", Compress: "壓縮", Trim: "剪輯", Merge: "合併", Audio: "音訊", Subtitle: "字幕", Image: "影像", Picture: "畫面",
		Info: "媒體資訊", Advanced: "全部參數", Filters: "濾鏡", Import: "匯入命令", Record: "錄製與推流",
	},
	En: {
		File: "File", Edit: "Edit", View: "View", Window: "Window", Help: "Help",
		About: "About Travisher", Settings: "Settings…", Services: "Services",
		Hide: "Hide Travisher", HideOthers: "Hide Others", ShowAll: "Show All", Quit: "Quit Travisher",
		Open: "Open Files…", Close: "Close Window",
		Undo: "Undo", Redo: "Redo", Cut: "Cut", Copy: "Copy", Paste: "Paste", PasteMatch: "Paste and Match Style", Delete: "Delete", All: "Select All",
		Home: "Home", Queue: "Queue",
		ActualSize: "Actual Size", ZoomIn: "Zoom In", ZoomOut: "Zoom Out", Fullscreen: "Enter Full Screen",
		Minimize: "Minimize", Zoom: "Zoom", Front: "Bring All to Front",
		Usage:     "Usage",
		Transcode: "Convert", Compress: "Compress", Trim: "Trim", Merge: "Merge", Audio: "Audio", Subtitle: "Subtitles", Image: "Image", Picture: "Picture",
		Info: "Media info", Advanced: "All parameters", Filters: "Filters", Import: "Import command", Record: "Record and stream",
	},
	Ja: {
		File: "ファイル", Edit: "編集", View: "表示", Window: "ウインドウ", Help: "ヘルプ",
		About: "Travisher について", Settings: "設定…", Services: "サービス",
		Hide: "Travisher を隠す", HideOthers: "ほかを隠す", ShowAll: "すべてを表示", Quit: "Travisher を終了",
		Open: "ファイルを開く…", Close: "ウインドウを閉じる",
		Undo: "取り消す", Redo: "やり直す", Cut: "カット", Copy: "コピー", Paste: "ペースト", PasteMatch: "ペーストしてスタイルを合わせる", Delete: "削除", All: "すべてを選択",
		Home: "ホーム", Queue: "キュー",
		ActualSize: "実際のサイズ", ZoomIn: "拡大", ZoomOut: "縮小", Fullscreen: "フルスクリーンにする",
		Minimize: "しまう", Zoom: "拡大/縮小", Front: "すべてを手前に移動",
		Usage:     "使い方",
		Transcode: "変換", Compress: "圧縮", Trim: "カット", Merge: "結合", Audio: "音声", Subtitle: "字幕", Image: "画像", Picture: "画面",
		Info: "メディア情報", Advanced: "すべてのパラメータ", Filters: "フィルタ", Import: "コマンドを読み込む", Record: "録画と配信",
	},
	Ko: {
		File: "파일", Edit: "편집", View: "보기", Window: "윈도우", Help: "도움말",
		About: "Travisher에 관하여", Settings: "설정…", Services: "서비스",
		Hide: "Travisher 가리기", HideOthers: "다른 항목 가리기", ShowAll: "모두 보기", Quit: "Travisher 종료",
		Open: "파일 열기…", Close: "윈도우 닫기",
		Undo: "실행 취소", Redo: "실행 복귀", Cut: "오려두기", Copy: "복사하기", Paste: "붙여넣기", PasteMatch: "붙여넣고 스타일 일치", Delete: "삭제", All: "전체 선택",
		Home: "홈", Queue: "대기열",
		ActualSize: "실제 크기", ZoomIn: "확대", ZoomOut: "축소", Fullscreen: "전체 화면 시작",
		Minimize: "최소화", Zoom: "확대/축소", Front: "모두 앞으로 가져오기",
		Usage:     "사용 방법",
		Transcode: "변환", Compress: "압축", Trim: "자르기", Merge: "합치기", Audio: "오디오", Subtitle: "자막", Image: "이미지", Picture: "화면",
		Info: "미디어 정보", Advanced: "전체 매개변수", Filters: "필터", Import: "명령 가져오기", Record: "녹화 및 송출",
	},
	Es: {
		File: "Archivo", Edit: "Edición", View: "Visualización", Window: "Ventana", Help: "Ayuda",
		About: "Acerca de Travisher", Settings: "Ajustes…", Services: "Servicios",
		Hide: "Ocultar Travisher", HideOthers: "Ocultar otros", ShowAll: "Mostrar todo", Quit: "Salir de Travisher",
		Open: "Abrir archivos…", Close: "Cerrar ventana",
		Undo: "Deshacer", Redo: "Rehacer", Cut: "Cortar", Copy: "Copiar", Paste: "Pegar", PasteMatch: "Pegar con el mismo estilo", Delete: "Eliminar", All: "Seleccionar todo",
		Home: "Inicio", Queue: "Cola",
		ActualSize: "Tamaño real", ZoomIn: "Ampliar", ZoomOut: "Reducir", Fullscreen: "Pantalla completa",
		Minimize: "Minimizar", Zoom: "Zoom", Front: "Traer todo al frente",
		Usage:     "Uso",
		Transcode: "Convertir", Compress: "Comprimir", Trim: "Recortar", Merge: "Unir", Audio: "Audio", Subtitle: "Subtítulos", Image: "Imagen", Picture: "Encuadre",
		Info: "Información", Advanced: "Todos los parámetros", Filters: "Filtros", Import: "Importar comando", Record: "Grabar y emitir",
	},
	Fr: {
		File: "Fichier", Edit: "Édition", View: "Présentation", Window: "Fenêtre", Help: "Aide",
		About: "À propos de Travisher", Settings: "Réglages…", Services: "Services",
		Hide: "Masquer Travisher", HideOthers: "Masquer les autres", ShowAll: "Tout afficher", Quit: "Quitter Travisher",
		Open: "Ouvrir des fichiers…", Close: "Fermer la fenêtre",
		Undo: "Annuler", Redo: "Rétablir", Cut: "Couper", Copy: "Copier", Paste: "Coller", PasteMatch: "Coller et adapter le style", Delete: "Supprimer", All: "Tout sélectionner",
		Home: "Accueil", Queue: "File",
		ActualSize: "Taille réelle", ZoomIn: "Agrandir", ZoomOut: "Réduire", Fullscreen: "Activer le mode plein écran",
		Minimize: "Réduire", Zoom: "Agrandir/Réduire", Front: "Tout ramener au premier plan",
		Usage:     "Utilisation",
		Transcode: "Convertir", Compress: "Compresser", Trim: "Découper", Merge: "Fusionner", Audio: "Audio", Subtitle: "Sous-titres", Image: "Image", Picture: "Cadrage",
		Info: "Infos média", Advanced: "Tous les paramètres", Filters: "Filtres", Import: "Importer une commande", Record: "Enregistrer et diffuser",
	},
	De: {
		File: "Ablage", Edit: "Bearbeiten", View: "Darstellung", Window: "Fenster", Help: "Hilfe",
		About: "Über Travisher", Settings: "Einstellungen…", Services: "Dienste",
		Hide: "Travisher ausblenden", HideOthers: "Andere ausblenden", ShowAll: "Alle einblenden", Quit: "Travisher beenden",
		Open: "Dateien öffnen…", Close: "Fenster schließen",
		Undo: "Widerrufen", Redo: "Wiederholen", Cut: "Ausschneiden", Copy: "Kopieren", Paste: "Einsetzen", PasteMatch: "Einsetzen und Stil anpassen", Delete: "Löschen", All: "Alles auswählen",
		Home: "Start", Queue: "Warteschlange",
		ActualSize: "Originalgröße", ZoomIn: "Vergrößern", ZoomOut: "Verkleinern", Fullscreen: "Vollbild ein",
		Minimize: "Im Dock ablegen", Zoom: "Zoomen", Front: "Alle nach vorne bringen",
		Usage:     "Verwendung",
		Transcode: "Konvertieren", Compress: "Komprimieren", Trim: "Schneiden", Merge: "Zusammenfügen", Audio: "Audio", Subtitle: "Untertitel", Image: "Bild", Picture: "Bildausschnitt",
		Info: "Medieninfo", Advanced: "Alle Parameter", Filters: "Filter", Import: "Befehl importieren", Record: "Aufnehmen und streamen",
	},
}

// Menu 返回指定语言的菜单文案。未知语言时回退到英文。
func Menu(locale Locale) MenuText {
	if locale == "" || locale == System {
		locale = DetectSystem()
	}
	if text, ok := menus[locale]; ok {
		return text
	}
	return menus[En]
}
