<!-- =============================================================================
HYDRA-UMC-TELEMETRY-COLLECTOR - Ingestion node for CAN, WebSocket and MQTT telemetry
Copyright (C) JuanenRac (Electro Hobby 3D) <electrohobby3d@gmail.com>
GPL-3.0-or-later - see LICENSE
============================================================================= -->

<p align="center">
  <img src="images/HYDRA_UMC_BANNER.svg" alt="HYDRA-UMC-TELEMETRY-COLLECTOR banner" width="100%">
</p>

# 📡 HYDRA-UMC-TELEMETRY-COLLECTOR

<p align="center"><a href="README.md">🇺🇸 English</a> | <a href="README_spa.md">🇪🇸 Español</a> | <a href="README_fra.md">🇫🇷 Français</a> | 🇮🇹 <b>Italiano</b> | <a href="README_deu.md">🇩🇪 Deutsch</a> | <a href="README_zho.md">🇨🇳 简体中文</a> | <a href="README_jpn.md">🇯🇵 日本語</a> | <a href="README_por.md">🇵🇹 Português</a></p>

### 🚀 Nodo di ingestione ad alto throughput per log CAN e WebSocket

<p align="center">
  <img src="https://img.shields.io/badge/License-GPL%203.0--or--later-blue.svg" alt="GPL 3.0 or later">
  <img src="https://img.shields.io/badge/Language-Go-orange.svg" alt="Language">
  <img src="https://img.shields.io/badge/Protocol-CAN%20%2F%20WebSocket-yellow.svg" alt="Protocol">
  <img src="https://img.shields.io/badge/Tests-309%20passing-2ea44f.svg" alt="Tests">
  <img src="https://img.shields.io/badge/Version-0.2.7-0f6cbd.svg" alt="Version">
  <img src="https://img.shields.io/badge/Maturity-functional-0F6CBD.svg" alt="Maturity">
</p>

---

> **Stato di sicurezza (safety e security):** questo ecosistema non è un sistema di sicurezza certificato. Non esiste ancora un percorso E-STOP hardware, né limiti o interblocchi imposti dal firmware; i comandi di movimento hanno mosso macchine reali solo su una stampante 3D e una macchina pick and place (non su una CNC né su un laser), e nessun arresto qui è una funzione di sicurezza; le immagini firmware sono controllate con CRC-32 e una firma Ed25519, e una compilazione di rilascio rifiuta le chiavi di sviluppo pubblicate (i bootloader di URTC dietro il relè non usano più una chiave condivisa: la scheda principale verifica un record Ed25519 rispetto a una tabella di chiavi pubbliche, e una scheda di espansione installa un'immagine solo se la scheda principale le ha confermato proprio quell'immagine); TLS e TLS reciproco sono opzionali e disattivati per impostazione predefinita; nessuna scheda propria è stata ancora assemblata o provata. Leggi la [base di sicurezza](https://github.com/JuanenRac/HYDRA-UMC-DOCS/blob/main/docs/SECURITY_BASELINE.md) e il [modello delle minacce](https://github.com/JuanenRac/HYDRA-UMC-DOCS/blob/main/docs/THREAT_MODEL.md) prima di fidarti di qualsiasi affermazione qui per la sicurezza di una persona.

---

## 📋 In breve

| | |
|---|---|
| Versione | `0.2.7` |
| Maturità | Funzionale |
| Test | 309 (`go test ./...`) |
| Tecnologia | Go / CAN/WebSocket parsers / bounded FIFO buffer / HTTP API |
| Destinazione | Il Raspberry Pi CM5 di una cella HYDRA-UMC |
| Su hardware reale | Non applicabile: nulla qui gira su hardware |

**Vai a:** [Panoramica](#-panoramica) · [Architettura](#-architettura) · [Sicurezza e protezione](#-sicurezza-e-protezione) · [Configurazione](#-configurazione) · [Avvio rapido](#-avvio-rapido) · [Test](#-test) · [Risoluzione dei problemi](#-risoluzione-dei-problemi) · [Struttura del repository](#-struttura-del-repository) · [Progetti correlati](#-progetti-correlati)

## 🚦 Stato del progetto

Ogni riga è una parte di questo repository e il semaforo dice a che punto è oggi. È scritta in base a ciò che il repository può mostrare (test, compilazioni, esecuzioni), non a ciò che è previsto.

🟢 Fatto e verificato · 🟡 Funziona, con limiti noti · 🟠 Fatto a metà o non ancora verificato · 🔴 Non fatto o non funzionante · ⚪ Non applicabile

| Area | Stato | Cosa significa qui |
|---|---|---|
| Software | 🟡 | Funziona per il suo scopo principale; la verifica di onestà di questo README elenca ciò che manca ancora |
| Test | 🟢 | 309 test automatici, eseguiti a ogni modifica |
| Hardware reale | ⚪ | Non applicabile: nulla qui gira su hardware |
| Interfaccia e protocolli | 🟡 | Le rotte o i messaggi offerti sono documentati e provati con un client; non tutti i client li hanno ancora usati |
| Integrazione | 🟡 | Funziona insieme agli altri servizi sul banco prova CM5 e i suoi messaggi seguono i contratti condivisi dell'SDK |
| Sicurezza | 🟡 | Il controllo degli accessi, i limiti d'ingresso o le firme sono implementati e provati su un computer; nessuno al di fuori del progetto li ha rivisti |
| Distribuzione | 🟡 | Installato come servizio sul banco prova CM5 con il suo installatore e la sua unità; riavviato a ogni aggiornamento |
| Esercizio | 🟡 | Espone /metrics nel formato testo di Prometheus con un riepilogo dello stato; non è ancora collegato a un pannello di monitoraggio |
| Aggiornamenti | 🟡 | Si aggiorna con HYDRA-UMC-UPDATER (treni firmati, copie di sicurezza e ripristino provati su un computer) |
| Documentazione | 🟢 | README in otto lingue, verificato rispetto al manifesto a ogni modifica |

## 🎯 Panoramica

**HYDRA-UMC-TELEMETRY-COLLECTOR** è il gateway di ingestione che riceve la telemetria inviata via HTTP e la scrive nel Datalake. Converte in campioni normalizzati i frame CAN e i messaggi JSON WebSocket che riceve; non ascolta un bus CAN da solo (previsto).

Normalizza e deduplica ingressi eterogenei, così che misure come un picco di corrente di un motore su un bus CAN possano essere correlate in seguito con altre serie (previsto: correlazione con risultati di inferenza IA di un Vision Node; tale inferenza non esiste ancora).

### Caratteristiche principali:
* 🚀 **Ingestione multi-protocollo:** Gestisce la telemetria CAN e WebSocket tramite una semplice API di ingestione HTTP e, se attivata (`-grpc-addr`, spenta per impostazione predefinita), tramite gRPC (`TelemetryIngest` dell'SDK, con token bearer facoltativo da file e TLS o TLS reciproco facoltativi). gRPC e Protocol Buffers sono le uniche dipendenze di terze parti del collettore; tutto il resto è la libreria standard di Go.
* ⚡ **Throughput:** pensato per la telemetria della fabbrica, non per catturare un bus: con i valori predefiniti il collector consegna fino a 250 campioni al secondo (un lotto da 500 ogni 2 s, in un'unica richiesta per lotto verso HYDRA-UMC-DATALAKE, oppure una richiesta per campione se quel datalake non ha la rotta dei lotti o con `-datalake-batch=false`); oltre, il buffer si riempie e l'ingestione risponde `503`.
* 🧬 **Normalizzazione dei dati:** Traduce i pacchetti binari grezzi in un formato JSON standardizzato. *(l'output Protobuf è pianificato, non implementato)*
* 🛡️ **Consegna con buffer:** un campione che il collector ha accettato non viene scartato durante un'interruzione del database o della rete: il lotto in consegna mantiene il suo posto e un buffer pieno rifiuta i campioni nuovi (`503`) invece di scartare quelli vecchi. Il buffer è in memoria: riavviare il collector ne fa perdere il contenuto.
* 🔁 **Deduplicazione sicura in caso di riconnessione:** Un numero di sequenza opzionale per produttore, tracciato in una finestra di riordino limitata, così che un dispositivo che si riconnette e reinvia i suoi ultimi messaggi non confermati non gonfi mai i conteggi di ingestione. *(implementato)*
* 🧭 **Input plausibile:** un timestamp in secondi invece che in millisecondi, o con più di 5 minuti di anticipo sull'orologio (`-max-future-skew`), e un `sourceId` troppo lungo o con caratteri invisibili vengono rifiutati (`400`); un produttore il cui contatore riparte dopo un riavvio viene riconosciuto (`producerResets` in `GET /stats`) invece di vedere i suoi nuovi campioni respinti come duplicati. *(implementato)*
* 🩺 **Diagnosi reale dei fallimenti:** Ogni fallimento di flush viene classificato come un rifiuto genuino dei dati da parte del sink rispetto a un problema di trasporto - esposto in `GET /stats` per una reale visibilità operativa. *(implementato)*
* 🧮 **Validazione dei campi finiti:** Un nome di campo vuoto o un valore numerico `NaN`/`Infinity`/`-Infinity` viene rifiutato (`400`) prima di raggiungere il buffer o un sink - la decodifica CAN passa per lo stesso `Sample.Validate()` dell'ingestione JSON. *(implementato)*
* 📊 **Metriche Prometheus:** `GET /metrics` espone gli stessi contatori in tempo reale di ingestione e perdita di `GET /stats` (ingeriti, scartati, in quarantena, errori di invio di trasporto o di dati non validi, occupazione del buffer) nel vero formato di testo di Prometheus. *(implementato)*
* 🧰 **Interruzioni, priorità e metriche protette (tutto opzionale):** `-spool <file>` conserva su disco i campioni di una lunga interruzione del datalake (limitata da `-spool-max-bytes`) e li reinvia per primi quando risponde di nuovo; `-priority tipo=livello,...` permette a un buffer pieno di scartare il campione meno importante per uno più importante (contato in `evicted`); `-datalake-permanent-statuses 401,403,404` scarta invece di riprovare all'infinito; `-metrics-token` fa richiedere un token a `GET /stats` e `GET /metrics`. Riportano la latenza dell'ultimo e del più lento invio e l'età del campione più vecchio nel buffer. Tutto è disattivato per impostazione predefinita. *(implementato)*
* 📉 **Riduzione dei campioni per tipo (facoltativa, disattivata per impostazione predefinita):** `-downsample tipo=intervalloMs[:funzione]` raggruppa i campioni di un tipo ad alta frequenza in un campione per intervallo di tempo e sorgente (media, minimo, massimo, ultimo o somma di ogni campo) prima di metterli nel buffer. Un intervallo chiuso non va mai perso quando il buffer è pieno, gli intervalli aperti vengono consegnati allo spegnimento, e `/stats` e `/metrics` contano i campioni raggruppati.
* 🚨 **Flusso verso il rilevatore di anomalie (facoltativo, disattivato per impostazione predefinita):** `-anomaly-url` con `-anomaly-rules tipo/campo=finestra` raccoglie i valori di un segnale per sorgente e invia ogni finestra completa a HYDRA-UMC-ANOMALY-DETECTOR non appena il datalake ha confermato i campioni, oltre alla via a lotti. È al meglio delle possibilità: una coda limitata scarta la nuova finestra quando è piena, un rilevatore irraggiungibile o una serie senza riferimento aumentano solo un contatore, e la consegna al datalake non viene mai ritardata. `/stats` riporta `anomaly`. Le finestre possono sovrapporsi: `tipo/campo=finestra@percentuale` (o `-anomaly-overlap`) ripete quella parte di ogni finestra nella successiva, da 0 (predefinito, nessuna sovrapposizione) a 90, e ogni campione resta conservato e contato una sola volta.
* 🛟 **Niente si perde in silenzio:** un campione rifiutato non ferma gli altri, un arresto consegna il buffer o lo conserva nella coda su disco, `/stats` dice quando e perché le consegne falliscono, e un produttore riavviato non viene scambiato per un reinvio. *(implementato)*
* 🩺 **Un `GET /health` uniforme, chiuso per impostazione predefinita:** `-health-open` (o `HYDRA_UMC_TELEMETRY_COLLECTOR_HEALTH_OPEN=1`) fa rispondere il servizio a `GET /health` con `{"status": "ok", "service": ..., "version": ...}`, lo stesso corpo in ogni servizio della famiglia; senza l'interruttore la route risponde `404` come una route inesistente. Chi non è in loopback deve presentare il token bearer del servizio, e il corpo non contiene percorsi, configurazione né segreti.
* 🪪 **L'identità di HYDRA-UMC-SERVER, disattivata per impostazione predefinita:** `-identity-key-file FILE` (o `HYDRA_UMC_TELEMETRY_COLLECTOR_IDENTITY_KEY_FILE=FILE`) fa accettare al servizio il token firmato che il server emette al login, oltre al proprio token: un visualizzatore può leggere ma non modificare, e una richiesta senza credenziali viene rifiutata anche in loopback. Senza l'interruttore non cambia nulla.

## 🧩 Ruolo in HYDRA-UMC

**HYDRA-UMC-TELEMETRY-COLLECTOR** riceve la telemetria da frame CAN, messaggi WebSocket e dallo stato MQTT dei bridge, scarta i duplicati di un rinvio, tiene un buffer limitato e consegna lotti a `HYDRA-UMC-DATALAKE`, con uno spool opzionale su disco per le interruzioni. Senza datalake stampa ciò che avrebbe scritto.

> **Piattaforma:** dove questo README dice CM5, intende il banco pilota che funziona oggi; la piattaforma di destinazione di HYDRA-UMC è un NVIDIA Jetson Orin NX da 16 GB, un progetto non costruito né provato.

## 🏛️ Architettura

<p align="center">
  <img src="images/architecture.svg" alt="HYDRA-UMC-TELEMETRY-COLLECTOR architecture" width="100%">
</p>

<details>
<summary>Versione testuale del diagramma (Mermaid)</summary>

```mermaid
flowchart LR
    CAN["Traffico bus CAN"] --> COLL["TELEMETRY-COLLECTOR"]
    WS["Flussi WebSocket"] --> COLL
    COLL --> PARSE["Packet Parser & Norm"]
    PARSE --> BUF["Buffer ad alta velocità"]
    BUF --> LAKE["HYDRA-UMC-DATALAKE"]
```

</details>

### ARCHITETTURA E DECISIONI DI PROGETTAZIONE

* **Perché `src/` è la radice del modulo Go, non la radice del repo.** Mantiene i file propri del modulo installabile (`main.go`, `version.go`, `go.mod`) separati dagli strumenti nella radice del repo (`bump_version.py`, `docker-compose.yml`) - `go build ./...` viene eseguito da dentro `src/`, non dalla radice del repo.
* **Perché la raccolta è separata da HYDRA-UMC-DATALAKE stesso.** La raccolta (interrogare HYDRA-UMC-SERVER, bufferizzare, raggruppare le scritture) è una preoccupazione legata all'I/O distinta da storage/query - tenerla come processo separato significa che un riavvio del collettore o un picco di contropressione non tocca il percorso di query proprio del data lake.
* **Perché un fallimento di scrittura nel sink rimette in coda il lotto invece di scartarlo - tranne l'unico campione che non avrà mai successo.** `src/collector` è ciò che sostiene davvero la promessa "Consegna con Buffer: zero perdita di dati": `FlushOnce` rimuove un lotto dal buffer solo quando `Sink.Write` lo conferma, e lo rimette proprio in testa in caso di fallimento di trasporto - un'interruzione reale riprova gli stessi campioni, non li perde. L'unica eccezione è un campione che il sink stesso ha rifiutato in modo PERMANENTE come non valido (vedi `sink.InvalidDataError` più sotto) - rimetterlo in coda incondizionatamente lo riportava in testa per sempre, bloccando ogni campione valido dietro di esso; ora viene invece messo in quarantena (scartato, conteggiato nel `quarantined` di `GET /stats`), mentre il resto del lotto continua a essere rimesso in coda normalmente. Il buffer (`src/buffer`) resta comunque limitato - un'interruzione che dura più della sua capacità SCARTA davvero l'eccesso più vecchio, un limite reale e onesto invece di promettere memoria infinita.
* **Perché CAN e WebSocket vengono entrambi analizzati nella stessa forma `Sample`.** `src/telemetry` normalizza entrambe le fonti eterogenee in un'unica struttura prima che qualsiasi cosa tocchi il buffer o il sink - il vero meccanismo dietro "un picco di corrente motore su CAN correttamente correlato con un risultato di un Vision Node": nessuna fase successiva deve sapere da quale protocollo è arrivato un campione.
* **Perché il formato dei frame CAN resta la convenzione propria v0 di questo progetto finché non si indica la tabella del contratto.** Per impostazione predefinita il collettore legge il codice di segnale di un byte del proprio formato v0. Con `-can-ids FILE` (il contratto `CanIds` dell'SDK, `contracts/can_ids.json`, lo stesso documento su cui si scrivono le tabelle del firmware) un frame viene classificato dal suo identificatore: il frame di salute di una scheda controller (`slot_base + slot * slot_window + 0x11`) diventa un campione `board_health` della sorgente `board-<slot>`, gli altri frame noti vengono contati e lasciati stare, un frame dell'arresto di emergenza diventa un campione `estop_frame` della sorgente `stack` (uno malformato viene segnalato, mai scartato), e un identificatore che il contratto non elenca viene rifiutato, mai indovinato. Il file viene controllato alla lettura, quindi uno sbagliato impedisce l'avvio. Nulla di tutto ciò è girato su una scheda.
* **Perché `DatalakeSink` scrive un campione per richiesta HTTP.** Il `POST /ingest` di HYDRA-UMC-DATALAKE riceve un campione, quindi una "scrittura a lotti" sono in realtà N richieste, in ordine, che si fermano al primo errore. `PartialWriteError` dice quante sono state confermate (`202`) e si ritenta solo il resto; un campione che il sink rifiuta come non valido (`400` o `413`) è l'unico scartato, e ciò che lo segue viene ritentato. Una riga duplicata può comparire solo se DATALAKE ha accettato una richiesta e la risposta si è persa, e DATALAKE conserva un valore per (sorgente, tipo, campo, timestamp): un nuovo invio sovrascrive invece di duplicare.
* **Come si inserisce nel resto dell'ecosistema.** Un servizio fratello sotto HYDRA-UMC-DATALAKE: riceve la telemetria che i produttori gli inviano via HTTP e la scrive nell'archivio condiviso di serie temporali. Non interroga nulla, e per ora nulla nell'ecosistema gli invia dati: resta da scrivere un produttore (una sottoscrizione ai delta dei robot del Server, un lettore SocketCAN sulla CM5).
* **Perché la deduplicazione è un package `dedup` separato, indicizzato su un `Sequence` opzionale, non un hash del contenuto stesso del campione.** Una riconnessione reale reinvia gli stessi identici byte, quindi l'hashing del contenuto funzionerebbe per quel caso - ma inghiottirebbe anche silenziosamente due campioni genuinamente diversi che per caso condividono tutti i campi (ad es. due letture di `0.0` a un secondo di distanza). Un numero di sequenza per produttore è ciò che un dispositivo reale deve già tracciare per i propri messaggi non confermati, quindi riutilizzarlo è il segnale onesto e reale - non una supposizione derivata da dati che in realtà non promettono unicità. `Sequence == 0`/omesso esclude completamente un produttore, quindi nulla del comportamento preesistente cambia per un dispositivo che non ne invia uno.
* **Perché `sink.InvalidDataError` porta l'`Index` del campione rifiutato all'interno del lotto.** Trovato durante l'audit del codice (P1): `DatalakeSink.Write` invia un campione per richiesta HTTP e si ferma al primo fallimento, quindi quando DATALAKE restituisce un vero HTTP 400 per un campione specifico, `Write` marca la posizione di quel campione nel lotto sull'errore stesso prima di restituirlo. `FlushOnce` usa questo per mettere in quarantena (scartare permanentemente, mai rimettere in coda) esattamente quel campione - riprovare gli stessi byte rifiutati non può mai avere successo - continuando comunque a rimettere in coda normalmente il resto del lotto, invece che l'intero lotto venga ritentato (e ribloccato) per sempre dietro un campione avvelenato. `quarantined` in `GET /stats` conta ogni campione scartato in questo modo, separatamente da `invalidDataErrors` (tentativi di flush, non campioni) e da `dropped` (un limite di capacità del buffer pieno, non un rifiuto permanente) - quindi niente di tutto ciò è uno scarto silenzioso, e `invalidDataErrors` contro `transportErrors` permette comunque a un operatore di distinguere "DATALAKE sta rifiutando i nostri dati" da "la rete verso DATALAKE è inattiva" senza dover indovinare dai log.

## 🖼️ Schermate

Catturate su un banco di prova con dati di esempio inventati e senza alcuna installazione reale dietro.

<p align="center">
  <img src="images/screenshots/ingest.png" alt="Ingresso della telemetria" width="100%">
</p>

<p align="center"><em>L'API HTTP locale accetta un campione di tipo WebSocket e un frame CAN, e `/stats` mostra il buffer.</em></p>

## 🔒 Sicurezza e protezione

| Minaccia | Difesa | Dove |
|---|---|---|
| Chiunque sulla rete alimenti le rotte di ingestione | Con un `-addr` non loopback e senza token il collettore rifiuta di avviarsi a meno che non sia dato `-allow-anonymous`; il token viene da `HYDRA_UMC_TELEMETRY_COLLECTOR_TOKEN` | `src/guard.go` |
| Campioni con data nel futuro lontano, o un'ondata di sorgenti | Un campione più di 5 minuti avanti rispetto all'orologio è rifiutato (`-max-future-skew`), gli identificatori di sorgente si fermano a 128 caratteri, i corpi a 1 MiB e la tabella di deduplicazione a 10 000 sorgenti | `src/telemetry/sample.go`, `src/api/api.go`, `src/dedup/dedup.go` |
| Credenziali del broker in chiaro | Nome utente e password per un broker di un'altra macchina richiedono `tls://` o l'esplicito `-mqtt-allow-plaintext`; la password viene da un file o da `HYDRA_UMC_TELEMETRY_MQTT_PASSWORD`, mai da un'opzione | `src/main.go`, `src/mqttin/client.go` |

## ⚙️ Configurazione

Tutto si imposta con opzioni; i segreti possono arrivare anche dall'ambiente.

| Variabile | Predefinito | Cosa imposta |
|---|---|---|
| `-addr` | `127.0.0.1:8092` | indirizzo dell'API HTTP |
| `-buffer` | `10000` | campioni trattenuti in attesa di consegna |
| `-flush-interval` | `2s` | ogni quanto si svuota il buffer |
| `-batch-size` | `500` | massimo di campioni per svuotamento |
| `-datalake-url` | nessuno | datalake in cui scrivere; vuoto stampa sull'output standard |
| `-token` / `HYDRA_UMC_TELEMETRY_COLLECTOR_TOKEN` | nessuno | token Bearer richiesto dalle rotte di ingestione |
| `-metrics-token` / `HYDRA_UMC_TELEMETRY_COLLECTOR_METRICS_TOKEN` | nessuno | token richiesto da `GET /stats` e `GET /metrics` |
| `-datalake-token` / `HYDRA_UMC_DATALAKE_TOKEN` | nessuno | token inviato al datalake con ogni campione |
| `-spool`, `-spool-max-bytes` | disattivato; 256 MiB | file che conserva i campioni di un'interruzione del datalake, e il suo tetto di dimensione |
| `-mqtt-url` | nessuno | broker da cui leggere lo stato dei bridge; vuoto lascia spento l'ingresso MQTT |

## 🚀 Avvio rapido

Richiede Go 1.24 o successivo.

```bash
./build.sh  # Linux, macOS (build.bat on Windows)
./run.sh -addr 127.0.0.1:8092
./run.sh -addr 127.0.0.1:8092 -datalake-url http://localhost:8095 -spool spool.jsonl
```

## 🧪 Test

309 test automatici si eseguono con `cd src && go test ./...`. Non richiedono hardware né nulla al di fuori di questa macchina.

La CI esegue `HYDRA_UMC_CI=1 python tools/ci_validate.py`, che controlla il manifesto, i documenti, gli otto README e le immagini.

## 🏗️ Compilazione e rilascio

Richiede Go >= 1.21. Una vera pipeline di ingestione con API HTTP, non solo
uno scheletro che compila.

```bash
# Linux/macOS
./build.sh
./run.sh -addr 127.0.0.1:8092 -datalake-url http://localhost:8095

# Windows
build.bat
run.bat -addr 127.0.0.1:8092 -datalake-url http://localhost:8095
```

`build` non cambia mai la versione (solo `python tools/hydra_project_tool.py bump` la alza) e compila il modulo Go
in `src/` in `build/telemetry-collector(.exe)`. `run` esegue il binario
compilato, inoltrando qualsiasi flag, e inizia ad ascoltare traffico
reale. `-datalake-url` punta i batch svuotati verso un'istanza reale e
in esecuzione di HYDRA-UMC-DATALAKE (`POST /ingest`,
`sink.DatalakeSink`) - se omesso, stampa invece i campioni svuotati su
stdout (`sink.ConsoleSink`), utile per eseguire questo collector in modo
autonomo:

Per impostazione predefinita il collector ascolta solo su loopback e le sue rotte di ingestione sono aperte ai chiamanti locali. Per ascoltare su un indirizzo di rete gli si deve dare un token Bearer (`-token`, oppure `HYDRA_UMC_TELEMETRY_COLLECTOR_TOKEN`; almeno 16 caratteri): `POST /ingest/can` e `POST /ingest/ws` richiedono allora `Authorization: Bearer <token>` (`/stats` e `/metrics` restano aperte perché uno scraper locale non abbia bisogno di alcun segreto). Un `-addr` non loopback senza token viene rifiutato all'avvio a meno che non si passi `-allow-anonymous`. Il corpo di una richiesta è limitato a 1 MiB (`413` oltre) e il server HTTP applica timeout di lettura, scrittura e inattività.

**Leggere i ponti via MQTT.** Con `-mqtt-url tcp://127.0.0.1:1883` (o `tls://broker:8883`, con `-mqtt-ca-file` per un'autorità privata) il collettore si iscrive anche a `hydra/bridges/+/state` e `hydra/bridges/+/availability` (`-mqtt-topics`) e trasforma ogni messaggio in un campione: `bridge_state` con ogni numero e ogni flag dello stato (un livello di annidamento) e un flag `machine_state.<valore>`, con l'`observed_at` del ponte come marca temporale, e `bridge_availability` con `online` 1 o 0. Uno stato trattenuto più vecchio di `-mqtt-max-age` (2 minuti per impostazione predefinita) è la memoria del broker, non una lettura, e viene saltato. Il nome utente viene da `-mqtt-username` o `HYDRA_UMC_TELEMETRY_MQTT_USER` e la password da `-mqtt-password-file` o `HYDRA_UMC_TELEMETRY_MQTT_PASSWORD`; le credenziali su una connessione in chiaro verso un'altra macchina sono rifiutate salvo con `-mqtt-allow-plaintext`. L'ingresso è spento per impostazione predefinita e `GET /stats` riporta connessione e conteggi sotto `mqtt`. Non ancora provato con il broker reale dell'ecosistema.

```bash
# Ingerire un campione di telemetria in stile WebSocket
curl -X POST localhost:8092/ingest/ws \
  -d '{"sourceId":"robot-1","kind":"motor_temp","timestamp":1700000000000,"fields":{"value":42.5}}'

# Ingerire un frame CAN (8 byte, base64 - vedi src/telemetry/can.go per il formato)
curl -X POST localhost:8092/ingest/can \
  -d '{"arbitrationId":7,"data":"AQAAUEEAAAA="}'

# Vedere cosa ha ingerito/svuotato/scartato il collector
curl localhost:8092/stats
```

```bash
cd src && go test ./...   # telemetry (round-trip CAN, validazione WS),
                           # buffer (FIFO limitato, contropressione, requeue),
                           # collector (il vero comportamento "non perdere
                           # dati durante un'interruzione del sink"), e api
                           # (round-trip HTTP reali via httptest)
```

## 🩺 Risoluzione dei problemi

| Vedi | Perché | Fai |
|---|---|---|
| HTTP 503 | Il buffer è pieno e nessuna priorità permette di scartare un campione in coda | Controlla il datalake, aggiungi `-spool`, aumenta `-buffer` o imposta `-priority` |
| HTTP 401 | È impostato un token e la richiesta non ne ha o ne ha uno sbagliato | Invia `Authorization: Bearer <token>` |

## 📂 Struttura del repository

<p align="center">
  <img src="images/repository-structure.svg" alt="Repository structure of HYDRA-UMC-TELEMETRY-COLLECTOR" width="100%">
</p>

<details>
<summary>Versione testuale dell'albero</summary>

```text
HYDRA-UMC-TELEMETRY-COLLECTOR/
├── src/                       Modulo Go
│   ├── go.mod                 Definizione del modulo
│   ├── version.go             const Version = "X.Y.Z"
│   ├── main.go                Punto di ingresso: collega tutto, avvia l'API HTTP
│   ├── guard.go               Guardia di avvio: solo loopback salvo token Bearer
│   ├── guard_test.go          Test della guardia di avvio solo loopback
│   ├── dockerfile_test.go     Test del file dell'immagine di container
│   ├── grpcin/                Ingestione gRPC del servizio TelemetryIngest dell'SDK (token bearer, TLS, TLS reciproco), spenta per impostazione predefinita; pb/ contiene il codice generato
│   ├── mqttin/                Trasforma ciò che i bridge dicono su MQTT (stato, disponibilità) in campioni di telemetria
│   ├── telemetry/             Tipo Sample + parser CAN/WebSocket (normalizzazione)
│   ├── canids/                Identificatori CAN letti dal contratto CanIds dell'SDK: il frame di salute di una scheda controller diventa un campione, gli altri frame noti restano
│   ├── buffer/                FIFO limitato con segnalazione di contropressione (Ring)
│   ├── dedup/                 Deduplicazione reale per sequenza per produttore (finestra di riordino)
│   ├── collector/             Orchestra ingestione+flush, riprova se il sink fallisce, dedup
│   ├── sink/                  Dove vanno i batch inviati (il data lake via HTTP o la console), classificazione degli errori di trasporto e dei dati non validi
│   ├── spool/                 Coda opzionale su disco che conserva i campioni di una lunga interruzione della destinazione
│   └── api/                   Handler JSON/HTTP semplici che avvolgono il collector
├── docs/                      documenti del progetto
├── images/                    Banner e schermate del README
├── systemd/                   unità di servizio
├── tools/                     strumenti del progetto e controlli della CI
├── .github/                   workflow di CI e modelli di segnalazione
├── bump_version.py            Incremento di versione stile contachilometri (eseguito solo dal comando `bump` esplicito)
├── bump_manifest_version.py   Sincronizza la versione di hydra-umc.project.json con quella nativa (--sync)
├── build.sh / build.bat       Valida e compila (compilare non cambia mai la versione)
├── Dockerfile                 immagine di container
├── run.sh / run.bat           Esecuzione reale: avvia il binario compilato
├── CHANGELOG.md               cosa è cambiato in ogni versione
├── build-test.sh              controllo di build senza modifiche
├── hydra-umc.project.json     manifesto: versione, maturità, famiglia
└── test.sh                    esegue i test
```

</details>

## 🗺️ Roadmap e limiti noti

**Limiti noti oggi**

* **Fase 1:** Ingestione ad alto throughput del Datalake e indicizzazione per l'analisi storica.
* **Fase 2:** Compressione edge del collettore di telemetria e protocolli di trasmissione sicuri.
* **Fase 3:** Rilevamento delle anomalie tramite apprendimento non supervisionato e analisi delle vibrazioni del motore.
* **Fase 4:** Compressione on-the-fly per l'ingestione massiva di log e ottimizzazione multi-protocollo.

## 🌍 Lingue

Questo README e i documenti del repository esistono in otto lingue: inglese, spagnolo, tedesco, francese, italiano, giapponese, cinese e portoghese (Portogallo). Sono scritti insieme e la CI verifica che gli otto file abbiano le stesse sezioni e gli stessi link. Questo repository non ha uno schermo né un catalogo di messaggi propri, quindi non ci sono stringhe di interfaccia da tradurre.

## 🔗 Progetti correlati

Questo progetto fa parte dell'ecosistema robotico HYDRA-UMC dello stesso autore (JuanenRac / Electro Hobby 3D). Vale la pena conoscerlo, poiché una richiesta potrebbe in realtà riguardare uno di questi invece di questo repository.

**Progetto Padre**
- **[HYDRA-UMC-DATALAKE](https://github.com/JuanenRac/HYDRA-UMC-DATALAKE)** — vero archivio di serie temporali basato su sqlite3, con una vera API HTTP di ingestione/query; il genitore di cui questo repository è un servizio di analisi specifico, all'interno del proprio livello di dati e analisi.

**Progetti Fratelli** — gli altri servizi di analisi del livello di dati e analisi proprio di HYDRA-UMC-DATALAKE
- **[HYDRA-UMC-ANOMALY-DETECTOR](https://github.com/JuanenRac/HYDRA-UMC-ANOMALY-DETECTOR)** — vero rilevatore di anomalie FFT + baseline statistica, con monitoraggio della deriva.
- **[HYDRA-UMC-PRODUCTION-REPORTS](https://github.com/JuanenRac/HYDRA-UMC-PRODUCTION-REPORTS)** — vero calcolo OEE/disponibilità sullo storico di DATALAKE, con esportazione CSV riproducibile.

**Direttamente Correlati**
- **[HYDRA-UMC-SERVER](https://github.com/JuanenRac/HYDRA-UMC-SERVER)** — il vero backend headless (REST/WebSocket) con cui parla davvero ogni client di controllo — la fonte dei log che questo progetto ingerisce.
- **[HYDRA-UMC](https://github.com/JuanenRac/HYDRA-UMC)** — il progetto della scheda madre del braccio robotico: host NVIDIA Jetson Orin NX + STM32H757 dual-core (la CM5 resta il banco pilota), pensato per coordinare fino a 8 bracci utensile via CAN-OTA/SPI-OTA (firmware in fase iniziale; nessuna scheda assemblata per ora); oggi usa la propria convenzione v0, tracciata onestamente come lavoro futuro anziché dichiarata completata.
- **[URTC](https://github.com/JuanenRac/URTC)** — firmware per la scheda fisica dell'Universal Robot Tool Controller, oltre 25 profili utensile su bus CAN — la vera tabella di ID CAN contro cui il formato CAN proprio di questo progetto è destinato a integrarsi col tempo; oggi usa la propria convenzione v0, tracciata onestamente come lavoro futuro anziché dichiarata completata.

**Fa Anche Parte dell'Ecosistema**

*Hardware e Piattaforma di Base*
- **[HYDRA-UMC-OS](https://github.com/JuanenRac/HYDRA-UMC-OS)** — livello prodotto riproducibile su Raspberry Pi OS per il CM5: agente in sola lettura, config/profili validati, provisioning WiFi al primo contatto.
- **[HYDRA-UMC-SDK](https://github.com/JuanenRac/HYDRA-UMC-SDK)** — il contratto JSON-Schema condiviso e la barriera software di controllo dei job contro cui ogni bridge valida i propri comandi (non è una funzione di sicurezza certificata).
- **[HYDRA-UMC-CONNECTOR-HUB](https://github.com/JuanenRac/HYDRA-UMC-CONNECTOR-HUB)** — registro dichiarativo e validatore di manifesti adattatore per connettori di macchine esterne; estende la propria idea di contratto dell'SDK alle macchine esterne senza sostituire i progetti di gateway industriale.

*Backend Centrale e Client*
- **[HYDRA-UMC-STUDIO](https://github.com/JuanenRac/HYDRA-UMC-STUDIO)** — dashboard di controllo web con visualizzazione 3D multi-robot in tempo reale.
- **[HYDRA-UMC-SUITE](https://github.com/JuanenRac/HYDRA-UMC-SUITE)** — centro di comando sciame desktop (PySide6) per più server contemporaneamente, pacchettizzato come eseguibile standalone.
- **[HYDRA-UMC-ANDROID-CONTROL](https://github.com/JuanenRac/HYDRA-UMC-ANDROID-CONTROL)** — app di controllo nativa per Android con login biometrico e un companion Wear OS abbinato.
- **[HYDRA-UMC-IOS-CONTROL](https://github.com/JuanenRac/HYDRA-UMC-IOS-CONTROL)** — app di controllo per iOS/iPadOS (SwiftUI) con sincronizzazione WebSocket in tempo reale.
- **[HYDRA-UMC-DSI](https://github.com/JuanenRac/HYDRA-UMC-DSI)** — interfaccia touch nativa per il touchscreen DSI da 7" a bordo, incorporata direttamente nel CM5.
- **[HYDRA-UMC-EDITOR-URDF](https://github.com/JuanenRac/HYDRA-UMC-EDITOR-URDF)** — creatore/editor grafico desktop di URDF che invia i modelli finiti al catalogo di STUDIO.
- **[HYDRA-UMC-EDITOR-STL](https://github.com/JuanenRac/HYDRA-UMC-EDITOR-STL)** — editor desktop di modelli STL, che trasforma/sostituisce/rimuove/aggiunge veri pezzi nello stesso catalogo di modelli modificato anche da HYDRA-UMC-EDITOR-URDF.
- **[HYDRA-UMC-BRIDGE-AMR](https://github.com/JuanenRac/HYDRA-UMC-BRIDGE-AMR)** — barriera di coordinamento per flotte AGV/AMR tramite un publisher MQTT VDA 5050 (testato solo contro una flotta emulata).
- **[HYDRA-UMC-BRIDGE-CNC](https://github.com/JuanenRac/HYDRA-UMC-BRIDGE-CNC)** — coordinatore ad alto livello per celle CNC con accesso a stato/byte di controllo GRBL (testato solo contro un emulatore).
- **[HYDRA-UMC-BRIDGE-DROIDS](https://github.com/JuanenRac/HYDRA-UMC-BRIDGE-DROIDS)** — barriera di coordinamento per droidi con zampe/umanoidi, con un mittente di comandi per Boston Dynamics Spot (testato solo contro un emulatore).
- **[HYDRA-UMC-BRIDGE-LASER](https://github.com/JuanenRac/HYDRA-UMC-BRIDGE-LASER)** — coordinatore per celle laser che legge 3 segnali GPIO di chiave/involucro/interblocco (testato solo contro un chip simulato; non può armare né far partire un laser).
- **[HYDRA-UMC-BRIDGE-OPENPNP](https://github.com/JuanenRac/HYDRA-UMC-BRIDGE-OPENPNP)** — coordinatore ad alto livello sicuro per il flusso schede del pick-and-place OpenPnP.
- **[HYDRA-UMC-BRIDGE-PRINTER3D](https://github.com/JuanenRac/HYDRA-UMC-BRIDGE-PRINTER3D)** — barriera di coordinamento sicura per stampanti 3D Moonraker/Klipper, con comandi di lavoro reali e controllati.
- **[HYDRA-UMC-BRIDGE-ROS2](https://github.com/JuanenRac/HYDRA-UMC-BRIDGE-ROS2)** — coordinatore con un trasporto ROS 2 rclpy importato in modo lazy (non ancora eseguito contro un'installazione ROS 2).
- **[HYDRA-UMC-BRIDGE-UAV](https://github.com/JuanenRac/HYDRA-UMC-BRIDGE-UAV)** — barriera di coordinamento per UAV dotati di fotocamera, con un mittente di comandi MAVLink (testato solo contro un emulatore).

*Piattaforma Strumenti URTC*
- **[URTC-FLASHER](https://github.com/JuanenRac/URTC-FLASHER)** — strumento desktop con GUI per il flashing delle schede URTC, CAN-OTA più SWD/JTAG a chip intero.
- **[URTC-TESTER](https://github.com/JuanenRac/URTC-TESTER)** — strumento desktop di diagnostica CAN-bus dal vivo per schede URTC, un pannello per profilo utensile.
- **[URTC-WEB-STUDIO](https://github.com/JuanenRac/URTC-WEB-STUDIO)** — alternativa basata su browser a URTC-TESTER tramite la Web Serial API, senza installazione locale.
- **[URTC-GATEWAY](https://github.com/JuanenRac/URTC-GATEWAY)** — gateway davanti al bus CAN di URTC: elenco di identificatori consentiti, limite di frequenza e chiave di sessione; software provato su computer, non ancora su un bus reale.

*Nodo IA Visione (Hailo-8)*
- **[HYDRA-UMC-VISION-NODE](https://github.com/JuanenRac/HYDRA-UMC-VISION-NODE)** — hub di integrazione per la pipeline di visione Hailo-8, con un vero controllo di prontezza hardware per fase.
- **[HYDRA-UMC-DETECTION-HEF](https://github.com/JuanenRac/HYDRA-UMC-DETECTION-HEF)** — registro reale di modelli compilati con verifica di caricamento sicuro per architettura Hailo/checksum.
- **[HYDRA-UMC-VISION-STREAMER](https://github.com/JuanenRac/HYDRA-UMC-VISION-STREAMER)** — generatore reale di pipeline GStreamer + config MediaMTX, con una vera barriera di integrazione HailoRT.
- **[HYDRA-UMC-VISUAL-SERVOING-API](https://github.com/JuanenRac/HYDRA-UMC-VISUAL-SERVOING-API)** — legge di correzione Position-Based Visual Servoing con autorizzazione condizionata allo stato di zona; ancora nessuna stima di posa da telecamera.
- **[HYDRA-UMC-SAFETY-ZONES](https://github.com/JuanenRac/HYDRA-UMC-SAFETY-ZONES)** — logica v0 di violazione zona, freschezza di calibrazione e richiesta E-STOP che legge le posizioni degli oggetti da un file; nessun rilevatore la alimenta e nessun E-STOP fisico è ancora collegato.

*Nodo IA Cognitivo (Hailo-10)*
- **[HYDRA-UMC-COGNITIVE-NODE](https://github.com/JuanenRac/HYDRA-UMC-COGNITIVE-NODE)** — hub di integrazione per la pipeline cognitiva Hailo-10 (orchestrazione LLM/VLA/voce).
- **[HYDRA-UMC-VLA-ENGINE](https://github.com/JuanenRac/HYDRA-UMC-VLA-ENGINE)** — vera codifica/decodifica di token d'azione e generazione di traiettoria per un modello Vision-Language-Action.
- **[HYDRA-UMC-VOICE-UI](https://github.com/JuanenRac/HYDRA-UMC-VOICE-UI)** — vero front-end vocale (VAD + parser di intenti) con un relay verso Watch limitato e soggetto a conferma.
- **[HYDRA-UMC-SEMANTIC-PLANNER](https://github.com/JuanenRac/HYDRA-UMC-SEMANTIC-PLANNER)** — vera scomposizione dei task basata su regole e recupero semantico degli errori sui codici errore MCU.
- **[HYDRA-UMC-DOCS-QA](https://github.com/JuanenRac/HYDRA-UMC-DOCS-QA)** — vera ricerca documentale TF-IDF (solo libreria standard) sui documenti Markdown di questo ecosistema.
- **[HYDRA-UMC-LOCAL-TECHNICIAN](https://github.com/JuanenRac/HYDRA-UMC-LOCAL-TECHNICIAN)** — tecnico di manutenzione IA locale e con cancelli di policy per l'ecosistema stesso - osserva, diagnostica e propone correzioni; i due livelli di rischio più alti non sono deliberatamente ancora implementati.

*Orchestrazione e Sciame*
- **[HYDRA-UMC-ORCHESTRATOR](https://github.com/JuanenRac/HYDRA-UMC-ORCHESTRATOR)** — hub di integrazione con un vero contratto di health-report gRPC/Protobuf e una macchina a stati di missione.
- **[HYDRA-UMC-JOB-DISPATCHER](https://github.com/JuanenRac/HYDRA-UMC-JOB-DISPATCHER)** — vera coda di lavori basata su priorità con deduplicazione, su una vera API HTTP.
- **[HYDRA-UMC-NODE-HEALING](https://github.com/JuanenRac/HYDRA-UMC-NODE-HEALING)** — vero watchdog di salute della flotta basato su gRPC, con retry/backoff e rilevamento di discrepanza d'identità.
- **[HYDRA-UMC-PATH-PLANNER-3D](https://github.com/JuanenRac/HYDRA-UMC-PATH-PLANNER-3D)** — vero pianificatore di percorsi 3D basato su RRT, con vera validazione delle collisioni ostacolo/spazio di lavoro.
- **[HYDRA-UMC-SWARM-SYNC](https://github.com/JuanenRac/HYDRA-UMC-SWARM-SYNC)** — vera sincronizzazione di stato CRDT LWW-Element-Map, con property test per la convergenza multi-cella.

*Gemello Digitale e Simulazione*
- **[HYDRA-UMC-TWIN](https://github.com/JuanenRac/HYDRA-UMC-TWIN)** — hub di integrazione per il motore di gemello digitale, con un vero contratto di sincronizzazione per compatibilità di versione.
- **[HYDRA-UMC-HIL-BRIDGE](https://github.com/JuanenRac/HYDRA-UMC-HIL-BRIDGE)** — router hardware-in-the-loop con un interblocco software di collisione tra simulazione e hardware reale (testato senza hardware reale).
- **[HYDRA-UMC-PHYSICS-REPLICA](https://github.com/JuanenRac/HYDRA-UMC-PHYSICS-REPLICA)** — vera cinematica diretta e validazione dei limiti articolari su un vero sottoinsieme URDF.
- **[HYDRA-UMC-SYNTHETIC-DATA-GEN](https://github.com/JuanenRac/HYDRA-UMC-SYNTHETIC-DATA-GEN)** — vero generatore procedurale di scene 2D con esportazione di annotazioni YOLO/COCO.

*Gateway Industriale*
- **[HYDRA-UMC-GATEWAY-INDUSTRIAL](https://github.com/JuanenRac/HYDRA-UMC-GATEWAY-INDUSTRIAL)** — hub di integrazione che inoltra ai protocolli industriali, con un vero livello di allowlist dei comandi/backpressure.
- **[HYDRA-UMC-OPCUA-SERVER](https://github.com/JuanenRac/HYDRA-UMC-OPCUA-SERVER)** — vero spazio di indirizzi OPC-UA, verificato con una vera sessione client del protocollo binario.
- **[HYDRA-UMC-MQTT-BROKER](https://github.com/JuanenRac/HYDRA-UMC-MQTT-BROKER)** — vero broker MQTT con autenticazione opzionale per client e ACL sui topic.
- **[HYDRA-UMC-MTCONNECT-ADAPTER](https://github.com/JuanenRac/HYDRA-UMC-MTCONNECT-ADAPTER)** — veri endpoint XML `/probe` e `/current` di MTConnect, con output in modalità degradata.

*Strumenti Complementari e Operazioni dell'Ecosistema*
- **[HYDRA-UMC-DASHBOARD-AI](https://github.com/JuanenRac/HYDRA-UMC-DASHBOARD-AI)** — pannelli Smart Summaries e Anomaly Highlighting su DATALAKE/ANOMALY-DETECTOR, con un fallback statistico onesto.
- **[HYDRA-UMC-TOOL-CLI](https://github.com/JuanenRac/HYDRA-UMC-TOOL-CLI)** — CLI di flotta con un vero e stabile contratto di exit-code, un client live reale della stessa API di HYDRA-UMC-SERVER.
- **[HYDRA-UMC-WATCH](https://github.com/JuanenRac/HYDRA-UMC-WATCH)** — app companion WearOS con schemi di avviso aptico e un relay vocale verso il telefono abbinato (non ancora eseguita su un orologio fisico).
- **[URTC-SMART-RACK](https://github.com/JuanenRac/URTC-SMART-RACK)** — firmware per un rack di montaggio schede con decodifica reale dell'ID utensile e logica di preriscaldamento Smart Idle.
- **[URTC-VISION-TOOL](https://github.com/JuanenRac/URTC-VISION-TOOL)** — firmware più un vero companion di visione Python per una testa utensile di ispezione termica/RGB.
- **[HYDRA-UMC-UPDATER](https://github.com/JuanenRac/HYDRA-UMC-UPDATER)** — strumento amministrativo desktop che scopre, clona e aggiorna ogni repository di questo ecosistema.
- **[HYDRA-UMC-OS-REBUILDER](https://github.com/JuanenRac/HYDRA-UMC-OS-REBUILDER)** — strumento desktop Windows/Linux che costruisce un'immagine della CM5 pronta da scrivere, precaricata con le versioni più aggiornate dell'ecosistema, con configurazione di primo avvio Wi-Fi/utente/SSH in stile Raspberry Pi Imager.
- **[HYDRA-UMC-OPS-AGENT](https://github.com/JuanenRac/HYDRA-UMC-OPS-AGENT)** — coordinatore di incidenti di manutenzione: un ruolo edge a basso privilegio raccoglie uno snapshot di inventario/salute sanificato, un ruolo control-plane lo rende in sola lettura e chiede a un provider di IA di suggerire una diagnosi - non applica mai una patch né distribuisce nulla.
- **[HYDRA-UMC-DEV-SERVER](https://github.com/JuanenRac/HYDRA-UMC-DEV-SERVER)** — host di sviluppo riproducibile (Raspberry Pi 5 / CM5) che conserva il codice sorgente dell'ecosistema ed esegue attività delimitate di build/test tramite una coda durevole; un ruolo di sviluppo dedicato, esplicitamente distinto da un CM5 operativo.

## 📚 Documentazione

Dove leggere di più:

* [Base di sicurezza dell'ecosistema](https://github.com/JuanenRac/HYDRA-UMC-DOCS/blob/main/docs/SECURITY_BASELINE.md)
* [Modello delle minacce dell'ecosistema](https://github.com/JuanenRac/HYDRA-UMC-DOCS/blob/main/docs/THREAT_MODEL.md)
* [Registro delle modifiche di questo repository](CHANGELOG.md)
* [Licenza di questo repository](LICENSE.md)

## 🤝 Contribuire e comunità

* Prima di una pull request esegui `HYDRA_UMC_CI=1 py -3 tools/ci_validate.py` (oppure `HYDRA_UMC_CI=1 python3 tools/ci_validate.py`): deve stampare `CI_VALIDATION=PASS`. Non eseguire `build.sh` né `build.bat` per questa verifica; compilare non è verificare.
* I otto README sono scritti da un'unica fonte in HYDRA-UMC-DOCS; non modificarli a mano. Cambia la fonte e riscrivili con `tools/make_readmes.py`.
* Non affermare in un README ciò che non è stato eseguito: scrivi «simulato» o «non provato su hardware» quando è la verità.
* Vedi [CONTRIBUTING.md](CONTRIBUTING.md), il [codice di condotta](CODE_OF_CONDUCT.md), [SECURITY.md](SECURITY.md) e [SUPPORT.md](SUPPORT.md).

## 👤 AUTORE

**JuanenRac (Electro Hobby 3D)** · electrohobby3d@gmail.com

## 📜 LICENZA

GPL-3.0-or-later - [LICENSE](LICENSE).
