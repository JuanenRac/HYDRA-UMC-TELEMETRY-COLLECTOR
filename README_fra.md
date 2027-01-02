<!-- =============================================================================
HYDRA-UMC-TELEMETRY-COLLECTOR - Ingestion node for CAN, WebSocket and MQTT telemetry
Copyright (C) JuanenRac (Electro Hobby 3D) <electrohobby3d@gmail.com>
GPL-3.0-or-later - see LICENSE
============================================================================= -->

<p align="center">
  <img src="images/HYDRA_UMC_BANNER.svg" alt="HYDRA-UMC-TELEMETRY-COLLECTOR banner" width="100%">
</p>

# 📡 HYDRA-UMC-TELEMETRY-COLLECTOR

<p align="center"><a href="README.md">🇺🇸 English</a> | <a href="README_spa.md">🇪🇸 Español</a> | 🇫🇷 <b>Français</b> | <a href="README_ita.md">🇮🇹 Italiano</a> | <a href="README_deu.md">🇩🇪 Deutsch</a> | <a href="README_zho.md">🇨🇳 简体中文</a> | <a href="README_jpn.md">🇯🇵 日本語</a> | <a href="README_por.md">🇵🇹 Português</a></p>

### 🚀 Nœud d'ingestion à haut débit pour les journaux CAN et WebSocket

<p align="center">
  <img src="https://img.shields.io/badge/License-GPL%203.0--or--later-blue.svg" alt="GPL 3.0 or later">
  <img src="https://img.shields.io/badge/Language-Go-orange.svg" alt="Language">
  <img src="https://img.shields.io/badge/Protocol-CAN%20%2F%20WebSocket-yellow.svg" alt="Protocol">
  <img src="https://img.shields.io/badge/Tests-293%20passing-2ea44f.svg" alt="Tests">
  <img src="https://img.shields.io/badge/Version-0.2.8-0f6cbd.svg" alt="Version">
  <img src="https://img.shields.io/badge/Maturity-functional-0F6CBD.svg" alt="Maturity">
</p>

---

> **État de la sûreté et de la cybersécurité :** cet écosystème n'est pas un système de sécurité certifié. Il n'existe pas encore de chaîne d'E-STOP matérielle, ni de limites ou de verrouillages imposés par le firmware; des commandes de mouvement n'ont déplacé de vraies machines que sur une imprimante 3D et une machine de placement (pick and place), pas sur une CNC ni un laser, et aucun arrêt ici n'est une fonction de sécurité ; les images de firmware sont contrôlées par CRC-32 et une signature Ed25519, et une compilation de version refuse les clés de développement publiées (les chargeurs d'URTC derrière le relais n'utilisent plus de clé partagée : la carte principale vérifie un enregistrement Ed25519 contre une table de clés publiques, et une carte d'extension n'installe une image que si la carte principale lui a confirmé cette image exacte) ; TLS et TLS mutuel sont optionnels et désactivés par défaut ; aucune carte propre n'a encore été assemblée ni testée. Lisez la [base de sécurité](https://github.com/JuanenRac/HYDRA-UMC-DOCS/blob/main/docs/SECURITY_BASELINE.md) et le [modèle de menaces](https://github.com/JuanenRac/HYDRA-UMC-DOCS/blob/main/docs/THREAT_MODEL.md) avant de vous fier à une affirmation d'ici pour la sécurité d'une personne.

---

## 📋 En un coup d'œil

| | |
|---|---|
| Version | `0.2.8` |
| Maturité | Fonctionnel |
| Tests | 293 (`go test ./...`) |
| Technologie | Go / CAN/WebSocket parsers / bounded FIFO buffer / HTTP API |
| Cible | Le Raspberry Pi CM5 d'une cellule HYDRA-UMC |
| Sur matériel réel | Sans objet : rien ici ne s'exécute sur du matériel |

**Aller à :** [Présentation](#-présentation) · [Architecture](#-architecture) · [Sécurité et protection](#-sécurité-et-protection) · [Configuration](#-configuration) · [Démarrage rapide](#-démarrage-rapide) · [Tests](#-tests) · [Dépannage](#-dépannage) · [Structure du dépôt](#-structure-du-dépôt) · [Projets liés](#-projets-liés)

## 🚦 État du projet

Chaque ligne est une partie de ce dépôt et le feu dit où elle en est aujourd'hui. Elle est écrite d'après ce que le dépôt peut montrer (tests, compilations, exécutions), pas d'après ce qui est prévu.

🟢 Fait et vérifié · 🟡 Fonctionne, avec des limites connues · 🟠 À moitié fait ou pas encore vérifié · 🔴 Pas fait ou ne fonctionne pas · ⚪ Sans objet

| Domaine | État | Ce que cela veut dire ici |
|---|---|---|
| Logiciel | 🟡 | Fonctionne pour son usage principal ; la vérification d'honnêteté de ce README liste ce qui manque encore |
| Tests | 🟢 | 293 tests automatiques, exécutés à chaque modification |
| Matériel réel | ⚪ | Sans objet : rien ici ne s'exécute sur du matériel |
| Interface et protocoles | 🟡 | Les routes ou les messages proposés sont documentés et testés avec un client ; tous les clients ne les ont pas encore utilisés |
| Intégration | 🟡 | Il fonctionne avec les autres services sur le banc d'essai CM5 et ses messages suivent les contrats partagés du SDK |
| Sécurité | 🟡 | Le contrôle d'accès, les limites d'entrée ou les signatures sont implémentés et testés sur un ordinateur ; personne hors du projet ne les a relus |
| Déploiement | 🟡 | Installé comme service sur le banc d'essai CM5 avec son installeur et son unité ; redémarré à chaque mise à jour |
| Exploitation | 🟡 | Expose /metrics au format texte de Prometheus avec un résumé de santé ; pas encore relié à un tableau de supervision |
| Mises à jour | 🟡 | Mis à jour par HYDRA-UMC-UPDATER (trains signés, sauvegardes et retour arrière testés sur un ordinateur) |
| Documentation | 🟢 | README en huit langues, vérifié par rapport au manifeste à chaque modification |

## 🎯 Présentation

**HYDRA-UMC-TELEMETRY-COLLECTOR** est la passerelle d'ingestion qui reçoit la télémétrie qui lui est envoyée en HTTP et l'écrit dans le Datalake. Elle convertit en échantillons normalisés les trames CAN et les messages JSON WebSocket qu'elle reçoit ; elle n'écoute pas elle-même de bus CAN (prévu).

Elle normalise et dédoublonne des entrées hétérogènes, afin que des mesures comme un pic de courant moteur sur un bus CAN puissent être corrélées plus tard avec d'autres séries (prévu : corrélation avec des résultats d'inférence IA d'un Vision Node ; une telle inférence n'existe pas encore).

### Caractéristiques principales :
* 🚀 **Ingestion multiprotocole :** Gère la télémétrie CAN et WebSocket via une API d'ingestion HTTP simple et, une fois activée (`-grpc-addr`, désactivée par défaut), via gRPC (`TelemetryIngest` du SDK, avec un jeton porteur optionnel lu dans un fichier et TLS ou TLS mutuel optionnels). gRPC et Protocol Buffers sont les seules dépendances tierces du collecteur ; tout le reste est la bibliothèque standard de Go.
* ⚡ **Débit :** conçu pour la télémétrie de l'usine, pas pour une capture de bus : avec les valeurs par défaut, le collector livre jusqu'à 250 échantillons par seconde (un lot de 500 toutes les 2 s, en une seule requête par lot vers HYDRA-UMC-DATALAKE, ou une requête par échantillon si ce datalake n'a pas la route de lots ou avec `-datalake-batch=false`) ; au-delà, le tampon se remplit et l'ingestion répond `503`.
* 🧬 **Normalisation des données :** Traduit les paquets binaires bruts en un format JSON standardisé. *(la sortie Protobuf est planifiée, non implémentée)*
* 🛡️ **Livraison tamponnée :** un échantillon que le collector a accepté n'est pas jeté pendant une panne de la base de données ou du réseau : le lot en cours de livraison garde sa place, et un tampon plein refuse les nouveaux échantillons (`503`) au lieu d'abandonner les anciens. Le tampon est en mémoire : redémarrer le collector perd son contenu.
* 🔁 **Déduplication sûre en cas de reconnexion :** Un numéro de séquence optionnel par producteur, suivi dans une fenêtre de réordonnancement bornée, pour qu'un appareil qui se reconnecte et renvoie ses derniers messages non acquittés ne gonfle jamais les comptes d'ingestion. *(implémenté)*
* 🧭 **Entrées plausibles :** un horodatage en secondes au lieu de millisecondes, ou de plus de 5 minutes en avance sur l'horloge (`-max-future-skew`), et un `sourceId` trop long ou avec des caractères invisibles sont refusés (`400`) ; un producteur dont le compteur repart de zéro après un redémarrage est reconnu (`producerResets` dans `GET /stats`) au lieu de voir ses nouveaux échantillons rejetés comme doublons. *(implémenté)*
* 🩺 **Diagnostic réel des échecs :** Chaque échec de vidage est classé comme un rejet réel des données par le sink par rapport à un problème de transport - exposé dans `GET /stats` pour une visibilité opérationnelle réelle. *(implémenté)*
* 🧮 **Validation de champs finis :** Un nom de champ vide ou une valeur numérique `NaN`/`Infinity`/`-Infinity` est rejeté (`400`) avant d'atteindre le buffer ou un sink - le décodage CAN passe par le même `Sample.Validate()` que l'ingestion JSON. *(implémenté)*
* 📊 **Métriques Prometheus :** `GET /metrics` expose les mêmes compteurs en direct d'ingestion et de perte que `GET /stats` (ingérés, abandonnés, en quarantaine, échecs d'envoi de transport ou de données invalides, occupation du tampon) au vrai format texte de Prometheus. *(implémenté)*
* 🧰 **Pannes, priorités et métriques protégées (tout est optionnel) :** `-spool <fichier>` garde sur disque les échantillons d'une longue panne du datalake (limitée par `-spool-max-bytes`) et les renvoie d'abord quand il répond de nouveau ; `-priority type=niveau,...` permet à un tampon plein d'abandonner l'échantillon le moins important pour un plus important (compté dans `evicted`) ; `-datalake-permanent-statuses 401,403,404` abandonne au lieu de réessayer indéfiniment ; `-metrics-token` fait exiger un jeton par `GET /stats` et `GET /metrics`. Ils indiquent la latence du dernier et du plus lent envoi et l'âge du plus ancien échantillon du tampon. Tout est désactivé par défaut. *(implémenté)*
* 📉 **Sous-échantillonnage par type (facultatif, désactivé par défaut) :** `-downsample type=intervalleMs[:fonction]` regroupe les échantillons d'un type à haute fréquence en un échantillon par intervalle de temps et par source (moyenne, minimum, maximum, dernier ou somme de chaque champ) avant de les mettre en tampon. Un intervalle clos n'est jamais perdu quand le tampon est plein, les intervalles ouverts sont livrés à l'arrêt, et `/stats` et `/metrics` comptent les échantillons regroupés.
* 🚨 **Flux vers le détecteur d'anomalies (facultatif, désactivé par défaut) :** `-anomaly-url` avec `-anomaly-rules type/champ=fenêtre` rassemble les valeurs d'un signal par source et envoie chaque fenêtre complète à HYDRA-UMC-ANOMALY-DETECTOR dès que le datalake a confirmé les échantillons, en plus de la voie par lots. C'est au mieux : une file bornée écarte la nouvelle fenêtre quand elle est pleine, un détecteur injoignable ou une série sans référence n'augmente qu'un compteur, et la livraison au datalake n'est jamais retardée. `/stats` indique `anomaly`. Les fenêtres peuvent se chevaucher : `type/champ=fenêtre@pourcentage` (ou `-anomaly-overlap`) reprend cette part de chaque fenêtre dans la suivante, de 0 (par défaut, sans chevauchement) à 90, et chaque échantillon n'est toujours gardé et compté qu'une fois.
* 🛟 **Rien ne se perd en silence :** un échantillon refusé n'arrête pas les autres, un arrêt livre le tampon ou le garde dans la file sur disque, `/stats` dit quand et pourquoi les livraisons échouent, et un producteur redémarré n'est pas pris pour un renvoi. *(implémenté)*
* 🩺 **Un `GET /health` uniforme, fermé par défaut :** `-health-open` (ou `HYDRA_UMC_TELEMETRY_COLLECTOR_HEALTH_OPEN=1`) fait répondre le service à `GET /health` par `{"status": "ok", "service": ..., "version": ...}`, le même corps dans chaque service de la famille ; sans l'interrupteur la route répond `404` comme une route inexistante. Un appelant hors loopback doit présenter le jeton bearer du service, et le corps ne contient ni chemin, ni configuration, ni secret.
* 🪪 **L'identité de HYDRA-UMC-SERVER, désactivée par défaut :** `-identity-key-file FICHIER` (ou `HYDRA_UMC_TELEMETRY_COLLECTOR_IDENTITY_KEY_FILE=FICHIER`) fait accepter au service le jeton signé que le serveur émet à la connexion, en plus de son propre jeton : un lecteur peut consulter mais pas modifier, et une requête sans justificatif est refusée même en loopback. Sans l'interrupteur, rien ne change.

## 🧩 Rôle dans HYDRA-UMC

**HYDRA-UMC-TELEMETRY-COLLECTOR** reçoit la télémétrie de trames CAN, de messages WebSocket et de l'état MQTT des bridges, écarte les doublons d'un renvoi, tient un tampon borné et livre des lots à `HYDRA-UMC-DATALAKE`, avec un spool optionnel sur disque pour les pannes. Sans datalake il affiche ce qu'il aurait écrit.

> **Plateforme :** là où ce README dit CM5, il s'agit du banc pilote qui fonctionne aujourd'hui ; la plateforme visée par HYDRA-UMC est un NVIDIA Jetson Orin NX 16 Go, une conception ni construite ni testée.

## 🏛️ Architecture

<p align="center">
  <img src="images/architecture.svg" alt="HYDRA-UMC-TELEMETRY-COLLECTOR architecture" width="100%">
</p>

<details>
<summary>Version texte du diagramme (Mermaid)</summary>

```mermaid
flowchart LR
    CAN["Trafic du bus CAN"] --> COLL["TELEMETRY-COLLECTOR"]
    WS["Flux WebSocket"] --> COLL
    COLL --> PARSE["Analyseur de paquets & Norm"]
    PARSE --> BUF["Tampon haute vitesse"]
    BUF --> LAKE["HYDRA-UMC-DATALAKE"]
```

</details>

### ARCHITECTURE & DÉCISIONS DE CONCEPTION

* **Pourquoi `src/` est la racine du module Go, pas la racine du dépôt.** Garde les propres fichiers du module installable (`main.go`, `version.go`, `go.mod`) séparés de l'outillage à la racine du dépôt (`bump_version.py`, `docker-compose.yml`) - `go build ./...` s'exécute depuis l'intérieur de `src/`, pas depuis la racine du dépôt.
* **Pourquoi la collecte est séparée de HYDRA-UMC-DATALAKE lui-même.** La collecte (interroger HYDRA-UMC-SERVER, mettre en tampon, grouper les écritures) est une préoccupation liée aux E/S distincte du stockage/de la requête - la garder comme processus séparé signifie qu'un redémarrage du collecteur ou un pic de contre-pression ne touche pas le propre chemin de requête du lac de données.
* **Pourquoi un échec d'écriture du sink remet le lot en file plutôt que de l'abandonner - sauf le seul échantillon qui ne réussira jamais.** `src/collector` est ce qui justifie réellement la promesse « Livraison bufferisée : zéro perte de données » : `FlushOnce` ne retire un lot du tampon qu'une fois que `Sink.Write` le confirme, et le remet directement en tête en cas d'échec de transport - une vraie panne fait réessayer les mêmes échantillons, elle ne les perd pas. La seule exception est un échantillon que le sink lui-même a rejeté DÉFINITIVEMENT comme invalide (voir `sink.InvalidDataError` ci-dessous) - le remettre en file sans condition le replaçait auparavant en tête pour toujours, bloquant tout échantillon valide derrière lui ; il est désormais mis en quarantaine (abandonné, comptabilisé dans le `quarantined` de `GET /stats`) à la place, tandis que le reste du lot est toujours remis en file normalement. Le tampon (`src/buffer`) reste borné cependant - une panne qui dépasse sa capacité fait bien perdre les plus anciens en excès, une vraie limite honnête plutôt qu'une promesse de mémoire infinie.
* **Pourquoi CAN et WebSocket se parsent tous deux vers la même forme `Sample`.** `src/telemetry` normalise les deux sources hétérogènes en une seule structure avant que quoi que ce soit ne touche le tampon ou le sink - le vrai mécanisme derrière « un pic de courant moteur sur CAN correctement corrélé à un résultat d'un Vision Node » : aucune étape en aval n'a besoin de savoir via quel protocole un échantillon est arrivé.
* **Pourquoi le format de trame CAN reste la convention propre v0 de ce projet tant que la table du contrat n'est pas donnée.** Par défaut le collecteur lit le code de signal d'un octet de son propre format v0. Avec `-can-ids FICHIER` (le contrat `CanIds` du SDK, `contracts/can_ids.json`, le même document sur lequel s'écrivent les tables du firmware) une trame est classée par son identifiant : la trame de santé d'une carte contrôleur (`slot_base + slot * slot_window + 0x11`) devient un échantillon `board_health` de la source `board-<slot>`, les autres trames connues sont comptées et laissées de côté, une trame de l'arrêt d'urgence devient un échantillon `estop_frame` de la source `stack` (une trame mal formée est signalée, jamais écartée), et un identifiant que le contrat ne liste pas est refusé, jamais deviné. Le fichier est vérifié à la lecture, un fichier faux empêche donc le démarrage. Rien de cela n'a tourné sur une carte.
* **Pourquoi `DatalakeSink` écrit un échantillon par requête HTTP.** Le `POST /ingest` de HYDRA-UMC-DATALAKE prend un échantillon, donc une "écriture par lot" correspond en réalité à N requêtes, dans l'ordre, qui s'arrêtent au premier échec. `PartialWriteError` indique combien ont été confirmées (`202`) et seul le reste est réessayé ; un échantillon que le sink rejette comme invalide (`400` ou `413`) est le seul à être écarté, et ce qui le suit est réessayé. Une ligne en double ne peut apparaître que si DATALAKE a accepté une requête et que la réponse s'est perdue, et DATALAKE conserve une valeur par (source, type, champ, horodatage) : un renvoi écrase au lieu de dupliquer.
* **Comment cela s'intègre au reste de l'écosystème.** Un service frère sous HYDRA-UMC-DATALAKE : il reçoit la télémétrie que les producteurs lui envoient en HTTP et l'écrit dans le magasin de séries temporelles partagé. Il n'interroge rien, et rien dans l'écosystème ne lui envoie encore de données : il reste à écrire un producteur (un abonnement aux deltas de robots du Server, un lecteur SocketCAN sur le CM5).
* **Pourquoi la déduplication est un package `dedup` séparé, indexé sur un `Sequence` optionnel, et non un hachage du contenu de l'échantillon lui-même.** Une vraie reconnexion renvoie les mêmes octets identiques, donc le hachage de contenu fonctionnerait pour ce cas - mais il avalerait aussi silencieusement deux échantillons réellement différents qui partagent par hasard tous les champs (par ex. deux lectures de `0.0` à une seconde d'intervalle). Un numéro de séquence par producteur est ce qu'un vrai appareil doit déjà suivre pour ses propres messages non acquittés, donc le réutiliser est le signal honnête et réel - pas une supposition tirée de données qui ne promettent pas réellement l'unicité. `Sequence == 0`/omis exclut entièrement un producteur, donc rien du comportement préexistant ne change pour un appareil qui n'en envoie pas.
* **Pourquoi `sink.InvalidDataError` porte l'`Index` de l'échantillon rejeté dans le lot.** Trouvé en auditant le code (P1) : `DatalakeSink.Write` envoie un échantillon par requête HTTP et s'arrête au premier échec, donc lorsque DATALAKE renvoie un vrai HTTP 400 pour un échantillon précis, `Write` marque la position de cet échantillon dans le lot sur l'erreur elle-même avant de la renvoyer. `FlushOnce` s'en sert pour mettre en quarantaine (abandonner définitivement, ne jamais remettre en file) exactement cet échantillon - réessayer les mêmes octets rejetés ne peut jamais réussir - tout en continuant à remettre en file le reste du lot normalement, plutôt que de réessayer (et de rebloquer) le lot entier pour toujours derrière un échantillon empoisonné. `quarantined` dans `GET /stats` comptabilise chaque échantillon ainsi abandonné, séparément de `invalidDataErrors` (des tentatives de flush, pas des échantillons) et de `dropped` (une limite de capacité du tampon plein, pas un rejet définitif) - rien de tout cela n'est donc un abandon silencieux, et `invalidDataErrors` face à `transportErrors` permet toujours à un opérateur de distinguer « DATALAKE rejette nos données » de « le réseau vers DATALAKE est en panne » sans avoir à deviner à partir des logs.

## 🖼️ Captures d'écran

Capturées sur un banc d'essai avec des données d'exemple fictives et sans installation réelle derrière.

<p align="center">
  <img src="images/screenshots/ingest.png" alt="Réception de la télémétrie" width="100%">
</p>

<p align="center"><em>L'API HTTP locale accepte une mesure de type WebSocket et une trame CAN, et `/stats` montre le tampon.</em></p>

## 🔒 Sécurité et protection

| Menace | Défense | Où |
|---|---|---|
| N'importe qui sur le réseau alimentant les routes d'ingestion | Avec un `-addr` non local et sans jeton le collecteur refuse de démarrer sauf si `-allow-anonymous` est donné ; le jeton vient de `HYDRA_UMC_TELEMETRY_COLLECTOR_TOKEN` | `src/guard.go` |
| Des échantillons datés du futur lointain, ou un déluge de sources | Un échantillon à plus de 5 minutes en avance sur l'horloge est refusé (`-max-future-skew`), les identifiants de source s'arrêtent à 128 caractères, les corps à 1 MiB et la table de déduplication à 10 000 sources | `src/telemetry/sample.go`, `src/api/api.go`, `src/dedup/dedup.go` |
| Identifiants du broker circulant en clair | Un nom d'utilisateur et un mot de passe pour un broker d'une autre machine exigent `tls://` ou le `-mqtt-allow-plaintext` explicite ; le mot de passe vient d'un fichier ou de `HYDRA_UMC_TELEMETRY_MQTT_PASSWORD`, jamais d'une option | `src/main.go`, `src/mqttin/client.go` |

## ⚙️ Configuration

Tout se règle par options ; les secrets peuvent aussi venir de l'environnement.

| Variable | Par défaut | Ce qu'elle définit |
|---|---|---|
| `-addr` | `127.0.0.1:8092` | adresse de l'API HTTP |
| `-buffer` | `10000` | échantillons retenus en attendant la livraison |
| `-flush-interval` | `2s` | fréquence de vidage du tampon |
| `-batch-size` | `500` | nombre maximal d'échantillons par vidage |
| `-datalake-url` | aucun | datalake où écrire ; vide, affiche sur la sortie standard |
| `-token` / `HYDRA_UMC_TELEMETRY_COLLECTOR_TOKEN` | aucun | jeton Bearer exigé par les routes d'ingestion |
| `-metrics-token` / `HYDRA_UMC_TELEMETRY_COLLECTOR_METRICS_TOKEN` | aucun | jeton exigé par `GET /stats` et `GET /metrics` |
| `-datalake-token` / `HYDRA_UMC_DATALAKE_TOKEN` | aucun | jeton envoyé au datalake avec chaque échantillon |
| `-spool`, `-spool-max-bytes` | désactivé ; 256 MiB | fichier qui garde les échantillons d'une panne du datalake, et son plafond de taille |
| `-mqtt-url` | aucun | broker d'où lire l'état des bridges ; vide, l'entrée MQTT reste éteinte |

## 🚀 Démarrage rapide

Nécessite Go 1.24 ou plus récent.

```bash
./build.sh  # Linux, macOS (build.bat on Windows)
./run.sh -addr 127.0.0.1:8092
./run.sh -addr 127.0.0.1:8092 -datalake-url http://localhost:8095 -spool spool.jsonl
```

## 🧪 Tests

293 tests automatiques s'exécutent avec `cd src && go test ./...`. Ils n'ont besoin ni de matériel ni de rien en dehors de cette machine.

La CI exécute `HYDRA_UMC_CI=1 python tools/ci_validate.py`, qui vérifie le manifeste, les documents, les huit README et les images.

## 🏗️ Compilation et publication

Nécessite Go >= 1.21. Un véritable pipeline d'ingestion avec une API HTTP,
pas seulement un squelette qui compile.

```bash
# Linux/macOS
./build.sh
./run.sh -addr 127.0.0.1:8092 -datalake-url http://localhost:8095

# Windows
build.bat
run.bat -addr 127.0.0.1:8092 -datalake-url http://localhost:8095
```

`build` ne change jamais la version (seule `python tools/hydra_project_tool.py bump` la fait monter) et compile le module Go
de `src/` vers `build/telemetry-collector(.exe)`. `run` exécute le binaire
compilé, en transmettant tout indicateur, et commence à écouter du vrai
trafic. `-datalake-url` fait pointer les lots vidangés vers une instance
réelle et en cours d'exécution de HYDRA-UMC-DATALAKE (`POST /ingest`,
`sink.DatalakeSink`) - à omettre pour afficher les échantillons vidangés
sur stdout à la place (`sink.ConsoleSink`), utile pour exécuter ce
collecteur de manière autonome :

Par défaut le collector n'écoute que sur loopback et ses routes d'ingestion sont ouvertes aux appelants locaux. Pour écouter sur une adresse réseau, il faut lui donner un jeton Bearer (`-token`, ou `HYDRA_UMC_TELEMETRY_COLLECTOR_TOKEN` ; au moins 16 caractères) : `POST /ingest/can` et `POST /ingest/ws` exigent alors `Authorization: Bearer <token>` (`/stats` et `/metrics` restent ouvertes pour qu'un collecteur local n'ait besoin d'aucun secret). Un `-addr` hors loopback sans jeton est refusé au démarrage, sauf si `-allow-anonymous` est passé. Le corps d'une requête est limité à 1 Mio (`413` au-delà) et le serveur HTTP applique des délais de lecture, d'écriture et d'inactivité.

**Lire les ponts par MQTT.** Avec `-mqtt-url tcp://127.0.0.1:1883` (ou `tls://broker:8883`, avec `-mqtt-ca-file` pour une autorité privée), le collecteur s'abonne aussi à `hydra/bridges/+/state` et `hydra/bridges/+/availability` (`-mqtt-topics`) et fait de chaque message un échantillon : `bridge_state` avec chaque nombre et chaque drapeau de l'état (un niveau d'imbrication) et un drapeau `machine_state.<valeur>`, horodaté avec l'`observed_at` du pont, et `bridge_availability` avec `online` à 1 ou 0. Un état retenu plus vieux que `-mqtt-max-age` (2 minutes par défaut) est la mémoire du broker et non une mesure, et il est ignoré. Le nom d'utilisateur vient de `-mqtt-username` ou `HYDRA_UMC_TELEMETRY_MQTT_USER` et le mot de passe de `-mqtt-password-file` ou `HYDRA_UMC_TELEMETRY_MQTT_PASSWORD` ; des identifiants sur une connexion en clair vers une autre machine sont refusés sauf avec `-mqtt-allow-plaintext`. L'entrée est désactivée par défaut et `GET /stats` rapporte sa connexion et ses compteurs sous `mqtt`. Pas encore essayé avec le vrai broker de l'écosystème.

```bash
# Ingérer un échantillon de télémétrie de type WebSocket
curl -X POST localhost:8092/ingest/ws \
  -d '{"sourceId":"robot-1","kind":"motor_temp","timestamp":1700000000000,"fields":{"value":42.5}}'

# Ingérer une trame CAN (8 octets, base64 - voir src/telemetry/can.go pour le format)
curl -X POST localhost:8092/ingest/can \
  -d '{"arbitrationId":7,"data":"AQAAUEEAAAA="}'

# Voir ce que le collecteur a ingéré/vidé/abandonné
curl localhost:8092/stats
```

```bash
cd src && go test ./...   # telemetry (aller-retour CAN, validation WS),
                           # buffer (FIFO borne, contre-pression, requeue),
                           # collector (le vrai comportement "ne pas
                           # perdre de donnees lors d'une panne du sink"),
                           # et api (allers-retours HTTP reels via httptest)
```

## 🩺 Dépannage

| Vous voyez | Parce que | Faites |
|---|---|---|
| HTTP 503 | Le tampon est plein et aucune priorité ne permet d'écarter un échantillon en file | Vérifiez le datalake, ajoutez `-spool`, augmentez `-buffer` ou définissez `-priority` |
| HTTP 401 | Un jeton est défini et la requête n'en a pas ou un faux | Envoyez `Authorization: Bearer <token>` |

## 📂 Structure du dépôt

<p align="center">
  <img src="images/repository-structure.svg" alt="Repository structure of HYDRA-UMC-TELEMETRY-COLLECTOR" width="100%">
</p>

<details>
<summary>Version texte de l'arborescence</summary>

```text
HYDRA-UMC-TELEMETRY-COLLECTOR/
├── src/                       Module Go
│   ├── go.mod                 Définition du module
│   ├── version.go             const Version = "X.Y.Z"
│   ├── main.go                Point d'entrée : relie tout, démarre l'API HTTP
│   ├── guard.go               Garde de démarrage : loopback uniquement sauf jeton Bearer
│   ├── guard_test.go          Tests de la garde de démarrage en boucle locale seule
│   ├── dockerfile_test.go     Tests du fichier de l'image de conteneur
│   ├── grpcin/                Ingestion gRPC du service TelemetryIngest du SDK (jeton porteur, TLS, TLS mutuel), désactivée par défaut ; pb/ garde le code généré
│   ├── mqttin/                Transforme ce que disent les bridges sur MQTT (état, disponibilité) en échantillons de télémétrie
│   ├── telemetry/             Type Sample + analyseurs CAN/WebSocket (normalisation)
│   ├── canids/                Identifiants CAN lus du contrat CanIds du SDK : la trame de santé d'une carte contrôleur devient un échantillon, les autres trames connues sont laissées
│   ├── buffer/                File FIFO bornée signalant la contre-pression (Ring)
│   ├── dedup/                 Déduplication réelle par séquence par producteur (fenêtre de réordonnancement)
│   ├── collector/             Orchestre ingestion+vidage, réessaie si le sink échoue, dédup
│   ├── sink/                  Où vont les lots envoyés (le data lake en HTTP ou la console), classification des erreurs de transport et de données invalides
│   ├── spool/                 File optionnelle sur disque qui garde les échantillons d'une longue panne de la destination
│   └── api/                   Handlers JSON/HTTP simples encapsulant le collecteur
├── docs/                      documents du projet
├── images/                    Bannière et captures du README
├── systemd/                   unité de service
├── tools/                     outils du projet et vérifications de la CI
├── .github/                   workflow de CI et modèles de tickets
├── bump_version.py            Incrément de version type compteur kilométrique (exécuté seulement par la commande `bump` explicite)
├── bump_manifest_version.py   Synchronise la version de hydra-umc.project.json avec la version native (--sync)
├── build.sh / build.bat       Valide et compile (compiler ne change jamais la version)
├── Dockerfile                 image de conteneur
├── run.sh / run.bat           Exécution réelle : lance le binaire compilé
├── CHANGELOG.md               ce qui a changé à chaque version
├── build-test.sh              vérification de build sans modification
├── hydra-umc.project.json     manifeste : version, maturité, famille
└── test.sh                    lance les tests
```

</details>

## 🗺️ Feuille de route et limites connues

**Limites connues aujourd'hui**

* **Phase 1 :** Ingestion à haut débit du Datalake et indexation pour l'analyse historique.
* **Phase 2 :** Compression à la périphérie du collecteur de télémétrie et protocoles de transmission sécurisés.
* **Phase 3 :** Détection d'anomalies à l'aide de l'apprentissage non supervisé et analyse des vibrations du moteur.
* **Phase 4 :** Compression à la volée pour l'ingestion massive de journaux et optimisation multi-protocole.

## 🌍 Langues

Ce README et les documents du dépôt existent en huit langues : anglais, espagnol, allemand, français, italien, japonais, chinois et portugais (Portugal). Ils sont écrits ensemble et la CI vérifie que les huit fichiers ont les mêmes sections et les mêmes liens. Ce dépôt n'a ni écran ni catalogue de messages propre, il n'y a donc aucune chaîne d'interface à traduire.

## 🔗 Projets liés

Ce projet fait partie de l'écosystème robotique HYDRA-UMC du même auteur (JuanenRac / Electro Hobby 3D). Bon à savoir, car une demande pourrait en réalité concerner l'un de ceux-ci plutôt que ce dépôt.

**Projet Parent**
- **[HYDRA-UMC-DATALAKE](https://github.com/JuanenRac/HYDRA-UMC-DATALAKE)** — vrai magasin de séries temporelles basé sur sqlite3, avec une vraie API HTTP d'ingestion/requête ; le parent dont ce dépôt est un service d'analytique spécifique, au sein de sa propre couche de données et analytique.

**Projets Frères** — les autres services d'analytique de la propre couche de données et analytique de HYDRA-UMC-DATALAKE
- **[HYDRA-UMC-ANOMALY-DETECTOR](https://github.com/JuanenRac/HYDRA-UMC-ANOMALY-DETECTOR)** — vrai détecteur d'anomalies FFT + ligne de base statistique, avec surveillance de dérive.
- **[HYDRA-UMC-PRODUCTION-REPORTS](https://github.com/JuanenRac/HYDRA-UMC-PRODUCTION-REPORTS)** — vrai calcul OEE/disponibilité sur l'historique de DATALAKE, avec export CSV reproductible.

**Directement Liés**
- **[HYDRA-UMC-SERVER](https://github.com/JuanenRac/HYDRA-UMC-SERVER)** — le vrai backend headless (REST/WebSocket) auquel parle réellement chaque client de contrôle — la source des journaux que ce projet ingère.
- **[HYDRA-UMC](https://github.com/JuanenRac/HYDRA-UMC)** — la conception de la carte mère du bras robotique : hôte NVIDIA Jetson Orin NX + STM32H757 double cœur (la CM5 reste le banc pilote), destinée à coordonner jusqu'à 8 bras-outils via CAN-OTA/SPI-OTA (firmware à un stade précoce ; aucune carte assemblée pour l'instant) ; aujourd'hui il utilise sa propre convention v0, suivie honnêtement comme travail futur plutôt que revendiquée comme terminée.
- **[URTC](https://github.com/JuanenRac/URTC)** — firmware pour la carte physique Universal Robot Tool Controller, plus de 25 profils d'outil sur bus CAN — la vraie table d'ID CAN contre laquelle le propre format CAN de ce projet est destiné à s'intégrer un jour ; aujourd'hui il utilise sa propre convention v0, suivie honnêtement comme travail futur plutôt que revendiquée comme terminée.

**Fait Également Partie de l'Écosystème**

*Matériel & Plateforme de Base*
- **[HYDRA-UMC-OS](https://github.com/JuanenRac/HYDRA-UMC-OS)** — couche produit reproductible sur Raspberry Pi OS pour le CM5 : agent en lecture seule, config/profils validés, provisionnement WiFi de premier contact.
- **[HYDRA-UMC-SDK](https://github.com/JuanenRac/HYDRA-UMC-SDK)** — le contrat JSON-Schema partagé et la barrière logicielle de contrôle des jobs contre laquelle chaque bridge valide ses commandes (pas une fonction de sécurité certifiée).
- **[HYDRA-UMC-CONNECTOR-HUB](https://github.com/JuanenRac/HYDRA-UMC-CONNECTOR-HUB)** — registre déclaratif et validateur de manifestes d'adaptateur pour les connecteurs de machines externes ; étend la propre idée de contrat du SDK aux machines externes sans remplacer les projets de passerelle industrielle.

*Backend Central & Clients*
- **[HYDRA-UMC-STUDIO](https://github.com/JuanenRac/HYDRA-UMC-STUDIO)** — tableau de bord de contrôle web avec visualisation 3D multi-robot en temps réel.
- **[HYDRA-UMC-SUITE](https://github.com/JuanenRac/HYDRA-UMC-SUITE)** — centre de commande d'essaim de bureau (PySide6) pour plusieurs serveurs à la fois, empaqueté en exécutable autonome.
- **[HYDRA-UMC-ANDROID-CONTROL](https://github.com/JuanenRac/HYDRA-UMC-ANDROID-CONTROL)** — application de contrôle Android native avec connexion biométrique et un compagnon Wear OS jumelé.
- **[HYDRA-UMC-IOS-CONTROL](https://github.com/JuanenRac/HYDRA-UMC-IOS-CONTROL)** — application de contrôle iOS/iPadOS (SwiftUI) avec synchronisation WebSocket en temps réel.
- **[HYDRA-UMC-DSI](https://github.com/JuanenRac/HYDRA-UMC-DSI)** — interface tactile native pour l'écran tactile DSI 7" embarqué, intégrée directement sur le CM5.
- **[HYDRA-UMC-EDITOR-URDF](https://github.com/JuanenRac/HYDRA-UMC-EDITOR-URDF)** — créateur/éditeur graphique de bureau pour URDF qui envoie les modèles terminés vers le propre catalogue de STUDIO.
- **[HYDRA-UMC-EDITOR-STL](https://github.com/JuanenRac/HYDRA-UMC-EDITOR-STL)** — éditeur de bureau de modèles STL, transformant/remplaçant/retirant/ajoutant de vraies pièces dans le même catalogue de modèles qu'édite aussi HYDRA-UMC-EDITOR-URDF.
- **[HYDRA-UMC-BRIDGE-AMR](https://github.com/JuanenRac/HYDRA-UMC-BRIDGE-AMR)** — frontière de coordination pour les flottes AGV/AMR via un éditeur MQTT VDA 5050 (testé uniquement contre une flotte émulée).
- **[HYDRA-UMC-BRIDGE-CNC](https://github.com/JuanenRac/HYDRA-UMC-BRIDGE-CNC)** — coordinateur haut niveau pour cellules CNC avec accès au statut/octets de contrôle GRBL (testé uniquement contre un émulateur).
- **[HYDRA-UMC-BRIDGE-DROIDS](https://github.com/JuanenRac/HYDRA-UMC-BRIDGE-DROIDS)** — frontière de coordination pour droïdes à pattes/humanoïdes, avec un émetteur de commandes Boston Dynamics Spot (testé uniquement contre un émulateur).
- **[HYDRA-UMC-BRIDGE-LASER](https://github.com/JuanenRac/HYDRA-UMC-BRIDGE-LASER)** — coordinateur de cellules laser lisant 3 signaux GPIO de clé/enceinte/verrouillage (testé uniquement contre une puce simulée ; il ne peut ni armer ni tirer un laser).
- **[HYDRA-UMC-BRIDGE-OPENPNP](https://github.com/JuanenRac/HYDRA-UMC-BRIDGE-OPENPNP)** — coordinateur haut niveau sûr pour le flux de cartes du pick-and-place OpenPnP.
- **[HYDRA-UMC-BRIDGE-PRINTER3D](https://github.com/JuanenRac/HYDRA-UMC-BRIDGE-PRINTER3D)** — frontière de coordination sûre pour imprimantes 3D Moonraker/Klipper, avec de vraies commandes de tâche contrôlées.
- **[HYDRA-UMC-BRIDGE-ROS2](https://github.com/JuanenRac/HYDRA-UMC-BRIDGE-ROS2)** — coordinateur avec un transport ROS 2 rclpy à importation paresseuse (pas encore exécuté contre une installation ROS 2).
- **[HYDRA-UMC-BRIDGE-UAV](https://github.com/JuanenRac/HYDRA-UMC-BRIDGE-UAV)** — frontière de coordination pour UAV équipés de caméra, avec un émetteur de commandes MAVLink (testé uniquement contre un émulateur).

*Plateforme d'Outils URTC*
- **[URTC-FLASHER](https://github.com/JuanenRac/URTC-FLASHER)** — outil de bureau à interface graphique pour flasher les cartes URTC, CAN-OTA plus SWD/JTAG puce complète.
- **[URTC-TESTER](https://github.com/JuanenRac/URTC-TESTER)** — outil de bureau de diagnostic CAN-bus en direct pour cartes URTC, un panneau par profil d'outil.
- **[URTC-WEB-STUDIO](https://github.com/JuanenRac/URTC-WEB-STUDIO)** — alternative basée navigateur à URTC-TESTER via la Web Serial API, sans installation locale.
- **[URTC-GATEWAY](https://github.com/JuanenRac/URTC-GATEWAY)** — passerelle devant le bus CAN d'URTC : liste d'identifiants autorisés, limite de débit et clé de session ; logiciel testé sur ordinateur, pas encore sur un bus réel.

*Nœud IA de Vision (Hailo-8)*
- **[HYDRA-UMC-VISION-NODE](https://github.com/JuanenRac/HYDRA-UMC-VISION-NODE)** — hub d'intégration pour le pipeline de vision Hailo-8, avec une vraie vérification de disponibilité matérielle par étape.
- **[HYDRA-UMC-DETECTION-HEF](https://github.com/JuanenRac/HYDRA-UMC-DETECTION-HEF)** — registre réel de modèles compilés avec vérification de chargement sécurisé par architecture Hailo/checksum.
- **[HYDRA-UMC-VISION-STREAMER](https://github.com/JuanenRac/HYDRA-UMC-VISION-STREAMER)** — générateur réel de pipeline GStreamer + config MediaMTX, avec une vraie frontière d'intégration HailoRT.
- **[HYDRA-UMC-VISUAL-SERVOING-API](https://github.com/JuanenRac/HYDRA-UMC-VISUAL-SERVOING-API)** — loi de correction Position-Based Visual Servoing avec autorisation conditionnée à l'état de zone ; pas encore d'estimation de pose par caméra.
- **[HYDRA-UMC-SAFETY-ZONES](https://github.com/JuanenRac/HYDRA-UMC-SAFETY-ZONES)** — logique v0 de violation de zone, de fraîcheur de calibration et de demande d'E-STOP qui lit les positions d'objets dans un fichier ; aucun détecteur ne l'alimente et aucun E-STOP physique n'y est encore relié.

*Nœud IA Cognitif (Hailo-10)*
- **[HYDRA-UMC-COGNITIVE-NODE](https://github.com/JuanenRac/HYDRA-UMC-COGNITIVE-NODE)** — hub d'intégration pour le pipeline cognitif Hailo-10 (orchestration LLM/VLA/voix).
- **[HYDRA-UMC-VLA-ENGINE](https://github.com/JuanenRac/HYDRA-UMC-VLA-ENGINE)** — vrai encodage/décodage de jetons d'action et génération de trajectoire pour un modèle Vision-Language-Action.
- **[HYDRA-UMC-VOICE-UI](https://github.com/JuanenRac/HYDRA-UMC-VOICE-UI)** — vrai front-end vocal (VAD + analyseur d'intention) avec un relais Watch borné et soumis à confirmation.
- **[HYDRA-UMC-SEMANTIC-PLANNER](https://github.com/JuanenRac/HYDRA-UMC-SEMANTIC-PLANNER)** — vraie décomposition de tâches basée sur des règles et récupération sémantique d'erreurs sur les codes d'erreur MCU.
- **[HYDRA-UMC-DOCS-QA](https://github.com/JuanenRac/HYDRA-UMC-DOCS-QA)** — vraie recherche documentaire TF-IDF (bibliothèque standard uniquement) sur les propres documents Markdown de cet écosystème.
- **[HYDRA-UMC-LOCAL-TECHNICIAN](https://github.com/JuanenRac/HYDRA-UMC-LOCAL-TECHNICIAN)** — technicien de maintenance IA local et à portes de politique pour l'écosystème lui-même - observe, diagnostique et propose des corrections ; les deux niveaux de risque les plus élevés ne sont délibérément pas encore implémentés.

*Orchestration & Essaim*
- **[HYDRA-UMC-ORCHESTRATOR](https://github.com/JuanenRac/HYDRA-UMC-ORCHESTRATOR)** — hub d'intégration avec un vrai contrat de rapport de santé gRPC/Protobuf et une machine à états de mission.
- **[HYDRA-UMC-JOB-DISPATCHER](https://github.com/JuanenRac/HYDRA-UMC-JOB-DISPATCHER)** — vraie file de tâches basée sur la priorité avec déduplication, via une vraie API HTTP.
- **[HYDRA-UMC-NODE-HEALING](https://github.com/JuanenRac/HYDRA-UMC-NODE-HEALING)** — vrai chien de garde de santé de flotte basé sur gRPC, avec retry/backoff et détection d'incohérence d'identité.
- **[HYDRA-UMC-PATH-PLANNER-3D](https://github.com/JuanenRac/HYDRA-UMC-PATH-PLANNER-3D)** — vrai planificateur de trajectoire 3D basé sur RRT, avec vraie validation des collisions obstacle/espace de travail.
- **[HYDRA-UMC-SWARM-SYNC](https://github.com/JuanenRac/HYDRA-UMC-SWARM-SYNC)** — vraie synchronisation d'état CRDT LWW-Element-Map, testée par propriétés pour la convergence multi-cellule.

*Jumeau Numérique & Simulation*
- **[HYDRA-UMC-TWIN](https://github.com/JuanenRac/HYDRA-UMC-TWIN)** — hub d'intégration pour le moteur de jumeau numérique, avec un vrai contrat de synchronisation par compatibilité de version.
- **[HYDRA-UMC-HIL-BRIDGE](https://github.com/JuanenRac/HYDRA-UMC-HIL-BRIDGE)** — routeur hardware-in-the-loop avec un verrouillage logiciel de collision entre simulation et matériel réel (testé sans matériel réel).
- **[HYDRA-UMC-PHYSICS-REPLICA](https://github.com/JuanenRac/HYDRA-UMC-PHYSICS-REPLICA)** — vraie cinématique directe et validation des limites articulaires sur un vrai sous-ensemble URDF.
- **[HYDRA-UMC-SYNTHETIC-DATA-GEN](https://github.com/JuanenRac/HYDRA-UMC-SYNTHETIC-DATA-GEN)** — vrai générateur procédural de scènes 2D avec export d'annotations YOLO/COCO.

*Passerelle Industrielle*
- **[HYDRA-UMC-GATEWAY-INDUSTRIAL](https://github.com/JuanenRac/HYDRA-UMC-GATEWAY-INDUSTRIAL)** — hub d'intégration relayant vers les protocoles industriels, avec une vraie couche de liste blanche de commandes/contre-pression.
- **[HYDRA-UMC-OPCUA-SERVER](https://github.com/JuanenRac/HYDRA-UMC-OPCUA-SERVER)** — vrai espace d'adressage OPC-UA, vérifié avec une vraie session client du protocole binaire.
- **[HYDRA-UMC-MQTT-BROKER](https://github.com/JuanenRac/HYDRA-UMC-MQTT-BROKER)** — vrai broker MQTT avec authentification par client optionnelle et ACL de sujets.
- **[HYDRA-UMC-MTCONNECT-ADAPTER](https://github.com/JuanenRac/HYDRA-UMC-MTCONNECT-ADAPTER)** — vrais points de terminaison XML MTConnect `/probe` et `/current`, avec sortie en mode dégradé.

*Outils Complémentaires & Opérations de l'Écosystème*
- **[HYDRA-UMC-DASHBOARD-AI](https://github.com/JuanenRac/HYDRA-UMC-DASHBOARD-AI)** — panneaux Smart Summaries et Anomaly Highlighting sur DATALAKE/ANOMALY-DETECTOR, avec un repli statistique honnête.
- **[HYDRA-UMC-TOOL-CLI](https://github.com/JuanenRac/HYDRA-UMC-TOOL-CLI)** — CLI de flotte avec un vrai contrat de codes de sortie stable, un vrai client en direct de la propre API de HYDRA-UMC-SERVER.
- **[HYDRA-UMC-WATCH](https://github.com/JuanenRac/HYDRA-UMC-WATCH)** — application compagnon WearOS avec des motifs d'alerte haptique et un relais vocal vers le téléphone jumelé (pas encore exécutée sur une montre physique).
- **[URTC-SMART-RACK](https://github.com/JuanenRac/URTC-SMART-RACK)** — firmware pour un rack de montage de cartes avec décodage réel d'ID d'outil et logique de préchauffage Smart Idle.
- **[URTC-VISION-TOOL](https://github.com/JuanenRac/URTC-VISION-TOOL)** — firmware plus un vrai compagnon de vision Python pour une tête d'outil d'inspection thermique/RGB.
- **[HYDRA-UMC-UPDATER](https://github.com/JuanenRac/HYDRA-UMC-UPDATER)** — outil administratif de bureau qui découvre, clone et met à jour chaque dépôt de cet écosystème.
- **[HYDRA-UMC-OS-REBUILDER](https://github.com/JuanenRac/HYDRA-UMC-OS-REBUILDER)** — outil de bureau Windows/Linux qui construit une image de la CM5 prête à graver, préchargée avec les versions les plus actuelles de l'écosystème, avec une configuration de premier démarrage Wi-Fi/utilisateur/SSH façon Raspberry Pi Imager.
- **[HYDRA-UMC-OPS-AGENT](https://github.com/JuanenRac/HYDRA-UMC-OPS-AGENT)** — coordinateur d'incidents de maintenance : un rôle edge à faible privilège collecte un instantané d'inventaire/santé assaini, un rôle control-plane le rend en lecture seule et demande à un fournisseur d'IA de suggérer un diagnostic - n'applique jamais de correctif ni ne déploie rien.
- **[HYDRA-UMC-DEV-SERVER](https://github.com/JuanenRac/HYDRA-UMC-DEV-SERVER)** — hôte de développement reproductible (Raspberry Pi 5 / CM5) qui héberge le code source de l'écosystème et exécute des tâches de compilation/test délimitées via une file d'attente durable ; un rôle de développement dédié, explicitement distinct d'un CM5 opérationnel.

## 📚 Documentation

Où lire la suite :

* [Base de sécurité de l'écosystème](https://github.com/JuanenRac/HYDRA-UMC-DOCS/blob/main/docs/SECURITY_BASELINE.md)
* [Modèle de menaces de l'écosystème](https://github.com/JuanenRac/HYDRA-UMC-DOCS/blob/main/docs/THREAT_MODEL.md)
* [Journal des modifications de ce dépôt](CHANGELOG.md)
* [Licence de ce dépôt](LICENSE.md)

## 🤝 Contribuer et communauté

* Avant une pull request, exécutez `HYDRA_UMC_CI=1 py -3 tools/ci_validate.py` (ou `HYDRA_UMC_CI=1 python3 tools/ci_validate.py`) : il doit afficher `CI_VALIDATION=PASS`. N'exécutez pas `build.sh` ni `build.bat` pour cette vérification ; compiler n'est pas vérifier.
* Les huit README sont écrits à partir d'une source unique dans HYDRA-UMC-DOCS ; ne les modifiez pas à la main. Changez la source et réécrivez-les avec `tools/make_readmes.py`.
* N'affirmez pas dans un README ce qui n'a pas tourné : écrivez « simulé » ou « non essayé sur matériel » quand c'est la vérité.
* Voir [CONTRIBUTING.md](CONTRIBUTING.md), le [code de conduite](CODE_OF_CONDUCT.md), [SECURITY.md](SECURITY.md) et [SUPPORT.md](SUPPORT.md).

## 👤 AUTEUR

**JuanenRac (Electro Hobby 3D)** · electrohobby3d@gmail.com

## 📜 LICENCE

GPL-3.0-or-later - [LICENSE](LICENSE).
