// Applies the saved theme before first paint. A separate file (not inline) so
// the Content-Security-Policy can forbid inline scripts.
(function(){try{var p=localStorage.getItem("drix-theme")||"system";var d=p==="dark"||(p==="system"&&matchMedia("(prefers-color-scheme: dark)").matches);document.documentElement.classList.toggle("dark",d);document.documentElement.style.colorScheme=d?"dark":"light"}catch(e){}})()
