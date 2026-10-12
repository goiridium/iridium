package root

// themeScript gives the page its light or dark theme before it paints: the
// one the user chose with the theme switcher, or else the one the operating
// system prefers. static/js/utils/dark_mode.js applies the same rule once the
// page runs, and follows the system until the user chooses.
const themeScript = `(function(){var root=document.documentElement,theme=null;` +
	`try{theme=localStorage.getItem("theme")}catch(e){}` +
	`var dark=theme==="dark"||(theme!=="light"&&!!window.matchMedia&&window.matchMedia("(prefers-color-scheme: dark)").matches);` +
	`root.classList.toggle("dark",dark);root.classList.toggle("light",!dark)})()`

// ThemeScript is the inline script that sets the theme, carrying the page's
// CSP nonce.
func ThemeScript(nonce string) string {
	return InjectNonces([]string{"<script>" + themeScript + "</script>"}, nonce)[0]
}
