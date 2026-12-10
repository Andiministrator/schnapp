# GitHub Actions — Grenzen, Abrechnung und Runner für öffentliche Repos
- URL: https://docs.github.com/en/actions/reference/limits, https://docs.github.com/en/actions/concepts/billing-and-usage,
  https://docs.github.com/en/actions/reference/runners/github-hosted-runners,
  https://docs.github.com/en/actions/reference/workflows-and-actions/dependency-caching,
  https://docs.github.com/en/site-policy/github-terms/github-terms-for-additional-products-and-features
  (abgerufen als Markdown über `https://docs.github.com/api/article/body?pathname=<Pfad>`)
- Abgerufen: 2026-12-10
- Herausgeber / Stand: GitHub Docs, Stand Abruf
- Verlässlichkeit: offiziell
## Kernaussagen
- Abrechnung: „GitHub Actions usage is free for standard GitHub-hosted runners in public repositories“ — ohne
  Minutengrenze; größere Runner („larger runners“) kosten auch in öffentlichen Repos.
- Grenzen (limits): Job-Laufzeit auf GitHub-Runnern **6 Stunden** (danach abgebrochen und gescheitert);
  Workflow-Lauf höchstens 35 Tage; Matrix höchstens **256 Jobs** je Lauf; gleichzeitige Jobs im Plan Free **20**.
- Cache: 10 GB je Repo (Voreinstellung, bei Nutzer-Repos bis 10 TB einstellbar); Einträge ohne Zugriff seit
  **7 Tagen** werden entfernt; bei Überschreitung verdrängt GitHub ältere Einträge.
- Runner für öffentliche Repos: Linux x64 mit **4 CPU, 16 GB RAM**, 14 GB SSD (`ubuntu-latest`); Linux arm64 ebenso;
  ein Einkern-Runner mit 5 GB.
- Nutzungsbedingungen (Additional Products, Abschnitt Actions): keine „activity that places a burden on our servers,
  where that burden is disproportionate to the benefits provided to users“; GitHub darf überwachen, bei Missbrauch
  Jobs beenden oder Actions einschränken. Ein Mutationstest des eigenen Projekts ist Entwicklungsarbeit, also
  bestimmungsgemäß; Maß halten (Matrix statt Dauerschleife, nicht je Push alles).
- Zeitgesteuerte Workflows werden in öffentlichen Repos nach 60 Tagen ohne Aktivität abgeschaltet (Websuche,
  billing-and-usage).
## Offene Punkte
- Keine feste Fair-Use-Zahl veröffentlicht.
