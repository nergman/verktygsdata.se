{{define "users"}}

    <div class="calculator users">
        <h2>Users!</h2>

        <form action="/add-user" method=POST id="registerForm">
            <input id="registerUserName" required type="string" placeholder="Username">
            <input id="registerPassword" required type="password" placeholder="Password">
            <input id="registerSubmit" type="submit" form="registerForm" value="Register"/>
        </form>
    </div>

    <script>
    </script>
{{ end }}
