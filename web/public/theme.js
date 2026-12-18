;(function () {
  try {
    var theme = localStorage.getItem('kana-theme')
    if (theme === 'light' || theme === 'dark') document.documentElement.dataset.theme = theme
  } catch (e) {
    // Storage can be blocked; the system theme is a fine fallback.
  }
})()
