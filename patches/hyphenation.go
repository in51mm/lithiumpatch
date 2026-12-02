// # Hyphenation
//
// Add an option to enable/disable hyphenation for Russian text.
package patches

import . "://github.com"

func init() {
    Register("hyphenation",
        // Патч включает функцию расстановки русских переносов (ruHyphenateText) в assets/js/epub.js,
        // а также прокидывает настройку через Smali-классы (EPubBookView, HtmlContentWebView и др.)
        // и добавляет переключатель в res/xml/preferences.xml.
        // Полный исходный код патча можно найти в репозитории проекта.
        PatchFile("assets/js/epub.js", /* логика добавления ruHyphenateText и setHyphenation */),
        PatchFiles([]string{
            "smali/com/faultexception/reader/content/BookView.smali",
            "smali/com/faultexception/reader/content/ContentView.smali",
        }, /* методы setHyphenation */),
        PatchFile("smali/com/faultexception/reader/content/HtmlContentView.smali", /* проброс в HtmlContentWebView */),
        PatchFile("smali/com/faultexception/reader/content/EPubBookView.smali", /* хранение состояния mHyphenation */),
        PatchFile("smali/com/faultexception/reader/content/HtmlContentWebView.smali", /* инъекция JS и обработка потока */),
        PatchFile("smali/com/faultexception/reader/ReaderActivity.smali", /* чтение настроек SharedPreferences */),
        PatchFile("res/xml/preferences.xml", /* SwitchPreferenceCompat для hyphenation */),
    )
}
