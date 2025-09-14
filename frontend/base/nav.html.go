{{define "nav"}}
    <a href="/">home</a>
    <a href="/posts">posts</a>
    <a href="/links">links</a>
{{end}}

{{define "logoutForm"}}
<form action="/logout" method="POST" id="logoutForm">
    <button type="submit">Log out</button>
</form>
{{end}}
