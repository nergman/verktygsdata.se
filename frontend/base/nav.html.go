{{define "nav"}}

<script>
    function btnLogin() {
        const navMain = document.getElementById('nav-main');
        if (!navMain.open)
            navMain.open = true
        
    }
</script>

<details id="nav-main">
    <summary>
        <div>verktygsdata.se</div>
        <output id="loginOutput" for="loginUserName loginPassword"></output>
        <label for="loginSubmit" tabindex="0" onclick="btnLogin()">Login</label>
    </summary>
    <section>
        <div>
            <a href="/millspeed">millspeed</a>
            <a href="/turningtime">turntime</a>
            <a href="/rodcalc">rodcalc</a>
            <a href="/users">users</a>
        </div>

        <form action="/login" method="POST" id="loginForm">
            <input id="loginUserName" required type="string" placeholder="Username">
            <input id="loginPassword" required type="password" placeholder="Password">
            <input class="_hidden" id="loginSubmit" type="submit" form="loginForm" value="Login"/>
        </form>
    </section>

</details>

{{end}}

{{define "logoutForm"}}
<form action="/logout" method="POST" id="logoutForm">
    <button type="submit">Log out</button>
</form>
{{end}}
