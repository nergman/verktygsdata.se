{{ define "home" }}
<div class="landing-container">
    <h1>verktygsdata.se</h1>
    <p>Digitala verktyg för skärande bearbetning.</p>
    
    <div class="utilities-grid">
        <div class="utility-card">
            <h3>Stångkalkylator</h3>
            <p>Beräkna optimal stånglängd för skärning med hänsyn till materialförluster och skärparametrar.</p>
            <a href="rodcalc/" class="utility-link">Öppna kalkylator</a>
        </div>
        
        <div class="utility-card">
            <h3>Svarvtidskalkylator</h3>
            <p>Beräkna bearbetningstid för svarvoperationer baserat på dimensioner och maskinparametrar.</p>
            <a href="svarvtid/" class="utility-link">Öppna kalkylator</a>
        </div>

        <div class="utility-card">
            <h3>Fräshastighetskalkylatorn</h3>
            <p>Beräkna varvtal och matning för fräsverktyg baserat på verktygsdiameter och material.</p>
            <a href="millspeed/" class="utility-link">Öppna kalkylator</a>
        </div>
    </div>
</div>
{{ end }}
