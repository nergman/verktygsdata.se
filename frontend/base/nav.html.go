{{define "nav"}}
    <a href="/millspeed">millspeed</a>
    <a href="/turningtime">turntime</a>
    <a href="/rodcalc">rodcalc</a>
{{end}}

{{define "logoutForm"}}
<form action="/logout" method="POST" id="logoutForm">
    <button type="submit">Log out</button>
</form>
{{end}}
