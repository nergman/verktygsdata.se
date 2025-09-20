{{ define "main" }}
<!DOCTYPE html>
<head>
  <meta charset="UTF-8">
  <title>{{ block "title" . -}}verktygsdata.se{{- end }}</title>
  <link rel="icon" href='data:image/svg+xml,<svg xmlns=%22http://www.w3.org/2000/svg%22 viewBox=%220 0 100 100%22><text y=%22.9em%22 font-size=%2290%22>
  🙀
  </text></svg>'>
  <link href="/static/style.css" rel="stylesheet">
  {{ if .DevelopmentMode }}
  <script>
    const eventSource = new EventSource('/live-reload');
    eventSource.onmessage = function(event) {
      if (event.data === 'reload') {
        window.location.reload();
      }
    };
  </script>
  {{ end }}
</head>

<body hx-boost="true">
  <nav>{{ template "nav" . }}</nav>
  <main>{{ .Yield }}</main>
  <footer>{{ template "foot" . }}</footer>
</body>

{{ end }}
