<div align="center">

![new-api](/web/public/logo.png)

# NextRouter

🍥 **Une passerelle LLM intelligente basée sur [new-api](https://github.com/QuantumNous/new-api) — API unifiées, Agent conscient de la passerelle et connaissances multilingues sur les modèles**

<p align="center">
  <a href="./README.zh_CN.md">简体中文</a> |
  <a href="./README.zh_TW.md">繁體中文</a> |
  <a href="./README.md">English</a> |
  <strong>Français</strong> |
  <a href="./README.ja.md">日本語</a>
</p>

<p align="center">
  <a href="./LICENSE">
    <img src="https://img.shields.io/badge/license-AGPLv3-brightgreen" alt="licence">
  </a><!--
  --><a href="https://hub.docker.com/r/webagentloop/nextrouter">
    <img src="https://img.shields.io/badge/docker-webagentloop%2Fnextrouter-blue" alt="docker">
  </a><!--
  --><a href="https://github.com/QuantumNous/new-api">
    <img src="https://img.shields.io/badge/fork%20of-QuantumNous%2Fnew--api-orange" alt="fork de QuantumNous/new-api">
  </a>
</p>

<p align="center">
  <a href="#-quest-ce-que-nextrouter">À propos</a> •
  <a href="#-les-nouveautés-de-nextrouter">Nouveautés</a> •
  <a href="#-démarrage-rapide">Démarrage</a> •
  <a href="#capabilities">Fonctionnalités</a> •
  <a href="#deployment">Déploiement</a> •
  <a href="#development">Développement</a> •
  <a href="#documentation">Documentation</a> •
  <a href="#-maintenance-suivi-de-lupstream">Maintenance</a> •
  <a href="#-licence">Licence</a>
  <br>
  <a href="https://trendshift.io/repositories/20180" target="_blank">
    <img src="https://trendshift.io/api/badge/repositories/20180" alt="QuantumNous%2Fnew-api | Trendshift" style="width: 250px; height: 55px;" width="250" height="55"/>
  </a>
  <br>
  <a href="https://hellogithub.com/repository/QuantumNous/new-api" target="_blank">
    <img src="https://api.hellogithub.com/v1/widgets/recommend.svg?rid=539ac4217e69431684ad4a0bab768811&claim_uid=tbFPfKIDHpc4TzR" alt="Featured｜HelloGitHub" style="width: 250px; height: 54px;" width="250" height="54" />
  </a><!--
  -->
  <a href="https://atomgit.com/QuantumNous/new-api" target="_blank">
    <img alt="AtomGit G-Star" src="https://atomgit.com/QuantumNous/new-api/star/new_badge.svg" width="250" height="55" />
  </a>
</p>

</div>

> 🔄 **Mises à jour roulantes, suivi de l'amont.** NextRouter fusionne en continu le `main` de [`QuantumNous/new-api`](https://github.com/QuantumNous/new-api). Le tag d'image roulant **`latest`** pointe vers la dernière version publiée avec succès (amont + modifications du fork) — un `docker pull` vous maintient à jour ; épinglez un tag versionné pour des déploiements reproductibles.

---

## 📝 Description du projet

New API est une passerelle IA auto-hébergée pour les applications, les agents et les équipes. Connectez vos fournisseurs de modèles, exposez une API commune à vos clients et gérez le routage, les accès, les usages et les coûts depuis une même console.

Utilisez-la pour partager des accès autorisés au sein d'une équipe, changer de fournisseur sans reconfigurer chaque client ou exploiter un service privé multi-modèles. Les fournisseurs incluent OpenAI, Anthropic, Google Gemini, Azure OpenAI, AWS Bedrock, Vertex AI, DeepSeek, Qwen et d'autres services compatibles.

> [!IMPORTANT]
> - Ce projet est exclusivement destiné aux scénarios de passerelle API d'IA légalement autorisés, d'authentification organisationnelle, de gestion multi-modèles, d'analyse d'utilisation, de comptabilisation des coûts et de déploiement privé.
> - Les utilisateurs doivent obtenir légalement les clés API, comptes, services de modèles et autorisations d'interface en amont, et doivent respecter les conditions d'utilisation en amont et les lois et réglementations applicables.
> - Lors de la fourniture de services d'IA générative au public, les utilisateurs doivent se conformer aux exigences réglementaires applicables et remplir toutes les obligations d'enregistrement, de licence, de sécurité du contenu, de vérification d'identité, de conservation des journaux, de fiscalité et d'autorisation en amont requises par leur juridiction.

<!-- -->

> [!WARNING]
> Lorsque vous exploitez ce projet en tant que service public d'IA générative ou service de revente d'API, les utilisateurs doivent d'abord remplir toutes les obligations requises en matière d'enregistrement, de licence, de sécurité du contenu, de vérification d'identité, de conservation des journaux, de fiscalité, de paiement et d'autorisation en amont.

---

## 🧭 Qu'est-ce que NextRouter

**NextRouter** est une passerelle LLM intelligente et un fork communautaire de [`QuantumNous/new-api`](https://github.com/QuantumNous/new-api) qui suit de près la branche `main` amont. Il conserve tout ce que new-api propose — agrégation de plus de 40 fournisseurs d'IA en amont (OpenAI, Claude, Gemini, Azure, AWS Bedrock, …) derrière une API unifiée, ainsi que gestion des utilisateurs, facturation, limitation de débit et tableau de bord d'administration — tout en reliant les connaissances de la passerelle à des workflows assistés par les modèles. Son Agent côté navigateur peut consulter les modèles exposés par la passerelle et la documentation maintenue par les administrateurs afin de répondre aux questions sur les modèles, les endpoints et l'intégration. Les administrateurs peuvent également utiliser un LLM pour générer et conserver les traductions des descriptions et documentations dynamiques des modèles (voir [Les nouveautés](#-les-nouveautés-de-nextrouter)).

Pour l'ensemble des fonctionnalités, la prise en charge des modèles, les formats d'API et la configuration, reportez-vous à la **documentation amont** : <https://docs.newapi.pro/en/docs>.

<p align="center">
  <a href="https://www.cherry-ai.com/" target="_blank">
    <img src="./docs/images/cherry-studio.png" alt="Cherry Studio" height="80" />
  </a><!--
  --><a href="https://github.com/iOfficeAI/AionUi/" target="_blank">
    <img src="./docs/images/aionui.png" alt="Aion UI" height="80" />
  </a><!--
  --><a href="https://bda.pku.edu.cn/" target="_blank">
    <img src="./docs/images/pku.png" alt="Université de Pékin" height="80" />
  </a><!--
  --><a href="https://www.aliyun.com/" target="_blank">
    <img src="./docs/images/aliyun.png" alt="Alibaba Cloud" height="80" />
  </a><!--
  --><a href="https://io.net/" target="_blank">
    <img src="./docs/images/io-net.png" alt="IO.NET" height="80" />
  </a>
</p>

---

## 🌱 À propos de ce fork et de sa relation avec l'amont

NextRouter est **basé sur [`QuantumNous/new-api`](https://github.com/QuantumNous/new-api)** (AGPLv3), lui-même basé sur [One API](https://github.com/songquanpeng/one-api) (MIT). Ce fork :

- Suit en continu la branche `main` amont. Les modifications spécifiques au fork sont autonomes et listées ci-dessous.
- Point de synchronisation amont actuel : `6e40d9a` (2026-12-04).
- Est responsable de ses propres modifications et les signale conformément à la section 7(c) de l'AGPLv3.
- **Préserve la mention d'attribution requise :** `Frontend design and development by New API contributors.`
- **Préserve un lien visible vers le projet original :** <https://github.com/QuantumNous/new-api>

Voir [Licence](#-licence) et [`NOTICE`](./NOTICE) pour les conditions complètes.

---

<!-- FORK-DELTA: NextRouter changes vs upstream QuantumNous/new-api.
     Update after merging any fork-only branch.
     Completeness check: git log --oneline --no-merges upstream/main..HEAD
     Last verified: 2026-12-09 -->

## ✨ Les nouveautés de NextRouter

> La liste ci-dessous présente les principales différences avec l'amont, sans prétendre être exhaustive. Consultez les [GitHub Releases](https://github.com/WebAgentLoop/nextrouter/releases) pour les changements complets de chaque version publiée ; pour les fonctionnalités amont, consultez la documentation officielle.

### 🤖 Agent navigateur conscient de la passerelle

Un nouveau module de barre latérale **Agent** (`/agent`, à activer sous *Profile → Sidebar modules*) implémente une boucle de conversation d'agent complète qui s'exécute entièrement dans le navigateur.

- Réutilise le relais playground `/pg/chat/completions` avec le format OpenAI function-calling ; fournit un registre d'outils intégré et un outil **calculatrice** (évaluation sûre d'expressions).
- **Pack d'outils de connaissance de la passerelle** : liste les modèles actuellement exposés et lit la documentation Markdown maintenue par les administrateurs, afin que l'Agent réponde aux questions propres à la plateforme sur les modèles, les endpoints et l'intégration.
- **Packs d'outils extensibles** : les administrateurs peuvent activer les connaissances intégrées de la passerelle et la recherche web optionnelle via Exa MCP, puis configurer le modèle, le groupe et les instructions système par défaut de l'Agent.
- Ajoute automatiquement le contexte actuel de la passerelle et de l'exécution aux prompts, et propose des points de départ pour la connaissance de la passerelle et la recherche web en temps réel ; les contrôles de saisie permettent de choisir les outils et d'effacer la conversation.
- Analyse en flux les appels d'outils ; agrège chaque tour de l'assistant en une seule carte avec un panneau **Process** repliable.
- Actions sur les messages : copier / régénérer / éditer (avec ou sans renvoi) / supprimer.
- Historique multi-sessions persisté dans **IndexedDB** (jusqu'à 50 sessions), avec renommer / basculer / supprimer.
- Un plafond d'itérations empêche les boucles d'appels d'outils incontrôlées ; traduit dans 7 langues.

### ⚡ Améliorations des canaux et du Relay

- **Force Stream** (paramètre de canal) : pour les amonts qui ne prennent en charge *que* le streaming, lorsqu'un client envoie une requête non streamée, la passerelle met en mémoire tampon le flux SSE et renvoie une seule réponse JSON non streamée (logique de mise en tampon côté backend + tests unitaires).
- Les commutateurs **Force Format / Force Stream** sont désormais disponibles pour les canaux **Advanced Custom** (auparavant uniquement pour le canal OpenAI).
- `/pg/chat/completions` est désormais proposé comme option de chemin entrant pour Advanced Custom.
- **Tâches de génération d'images asynchrones** : fournit des routes de soumission/consultation compatibles OpenAI et un routage conscient des capacités afin que les requêtes asynchrones utilisent, si nécessaire, des canaux d'images synchrones, tout en préservant les contraintes de nouvelle tentative asynchrone lors du repli.
- La conversion Claude préserve les images contenues dans les résultats d'outils OpenAI et normalise ces résultats pour assurer la compatibilité avec le protocole amont.

### 🧩 Gestion des modèles

- **Boîte de dialogue de gestion des vendeurs** : liste tous les vendeurs de modèles avec édition / suppression / ajout (auparavant uniquement la création), avec réessai en cas d'erreur.
- **Fusion du modèle d'endpoints** : l'enregistrement fusionne désormais au lieu de tout remplacer ; un JSON d'endpoints existant invalide déclenche un avertissement avant la fusion.
- **Visibilité configurable de la place des modèles** : les administrateurs peuvent exiger une configuration de modèle activée (correspondance exacte ou par règle de nom) avant l'affichage dans le catalogue, sans modifier le routage des canaux.
- **Documentation Markdown des modèles** : les administrateurs peuvent maintenir des guides propres à chaque modèle, affichés dans le catalogue et accessibles à l'Agent conscient de la passerelle.
- **Traductions persistantes du contenu des modèles** : les administrateurs déclenchent manuellement la traduction LLM des descriptions et de la documentation ; traductions, empreintes du contenu source, états et erreurs sont conservés par langue, avec langue source/par défaut configurable et détection du contenu obsolète.

### 📊 Observabilité des performances

- **Taux de cache hit au niveau des tokens** : enregistre les tokens d'entrée mis en cache et le total des tokens d'entrée, calcule le taux de cache hit par modèle, groupe et période, puis affiche les performances actuelles et récentes du cache dans les badges et les détails de performance des modèles.

### 🧭 Ergonomie de la console et analyses

- Les noms des clés API peuvent être copiés directement depuis leur tableau.
- Les classements d'utilisation proposent une période couvrant tout l'historique en plus des plages existantes.

### 💰 Portefeuille et paiements

- Correction de l'affichage du montant du portefeuille pour le mode de devise personnalisée (CUSTOM) et le fournisseur de paiement Waffo Pancake.
- Grand livre à voie unique en devise de base (`decimal(24,8)`) avec symbole personnalisable — facturation, soldes et journaux soldés en monnaie de base, rupture complète avec les unités de quota en amont.
- Suppression totale du multiplicateur `BillingRate` — la monnaie de base égale les montants USD (`money = quota / legacy QuotaPerUnit`), seul le symbole est personnalisable.

### 📦 Versions et déploiement

- Le workflow de publication manuel construit et signe nativement les images Docker amd64 / arm64, puis ne promeut `latest` qu'après la réussite du manifeste multi-architecture.
- Chaque version publie aussi dans la GitHub Release des binaires Linux, macOS et Windows avec sommes de contrôle pour amd64 / arm64, avec les changements classés, le digest de l'image et la commande de retour arrière.
- Le vérificateur de mises à jour de la maintenance suit les versions de NextRouter plutôt que les seules versions amont.
- Un Cloudflare Worker optionnel fournit un mode de déploiement proxy léger.

<!-- /FORK-DELTA -->

---

### Avec Docker Compose (recommandé)

```bash
# Cloner le fork
git clone https://github.com/WebAgentLoop/nextrouter.git
cd nextrouter

# Éditer la configuration docker-compose.yml
nano docker-compose.yml

# Démarrer le service
docker-compose up -d
```

<details>
<summary><strong>Avec les commandes Docker</strong></summary>

```bash
# Récupérer la dernière image
docker pull webagentloop/nextrouter:latest

# Avec SQLite (par défaut)
docker run --name nextrouter -d --restart always \
  -p 3000:3000 \
  -e TZ=Asia/Shanghai \
  -v ./data:/data \
  webagentloop/nextrouter:latest

# Avec MySQL
docker run --name nextrouter -d --restart always \
  -p 3000:3000 \
  -e SQL_DSN="root:123456@tcp(localhost:3306)/oneapi" \
  -e TZ=Asia/Shanghai \
  -v ./data:/data \
  webagentloop/nextrouter:latest
```

> **💡 Astuce :** `-v ./data:/data` enregistre les données dans le dossier `data` du répertoire courant ; utilisez un chemin absolu comme `-v /votre/chemin/perso:/data` si vous préférez.

<a id="capabilities"></a>

## Fonctionnalités

| Domaine | Possibilités |
| --- | --- |
| Accès aux modèles | OpenAI Chat Completions, Responses, Anthropic Messages et Gemini ; streaming, outils, raisonnement et entrées multimodales selon le fournisseur |
| Routage | Correspondance des noms de modèles, priorités et poids des canaux, tentatives supplémentaires, affinité de canal et gestion de plusieurs clés |
| Usages et coûts | Quotas, abonnements, journaux d'utilisation, comptabilisation du cache et tarification par paliers fondée sur des expressions |
| Contrôle d'accès | Utilisateurs, groupes, permissions fines et restrictions des clés API ; OAuth/OIDC, clés d'accès, double authentification et gestion des sessions |
| Tâches asynchrones | Extensions JavaScript pour les API de tâches d'image, de vidéo et autres, avec suivi d'état et récupération des résultats |
| Console web | Gestion des canaux et modèles, journaux d'utilisation et d'audit, playground ; interface en anglais, chinois simplifié et traditionnel, français, japonais, russe et vietnamien |

### Protocoles et points d'accès

| Interface | Points d'accès courants |
| --- | --- |
| OpenAI Chat / Responses | `POST /v1/chat/completions`, `POST /v1/responses` |
| Anthropic Messages | `POST /v1/messages` |
| Gemini | `POST /v1beta/models/{model}:generateContent`, `POST /v1beta/models/{model}:streamGenerateContent` |
| Realtime / Responses WebSocket | `GET /v1/realtime`, `GET /v1/responses` (mise à niveau WebSocket) |
| Images / audio | `/v1/images/generations`, `/v1/images/edits`, `/v1/audio/speech`, `/v1/audio/transcriptions`, `/v1/audio/translations` |
| Embeddings / rerank | `POST /v1/embeddings`, `POST /v1/rerank` |
| Extensions de tâches | `POST /v1/tasks/{pluginKey}`, `GET /v1/tasks/{taskId}`, ainsi que les routes déclarées par chaque extension |

[RelayKit](./relaykit/README.md) convertit les requêtes, réponses et flux entre les quatre protocoles textuels. Les capacités disponibles dépendent du canal, du modèle amont et du chemin de conversion ; certains outils et champs propres à un protocole ne sont pas entièrement transposables. WebSocket nécessite également un fournisseur et une configuration de canal compatibles.

Ce README décrit le code source actuel. Consultez les notes de la version que vous déployez.

<a id="quick-start"></a>

## Démarrage rapide

### Essai local avec Docker

Cette commande démarre une instance SQLite accessible uniquement depuis la machine locale :

```bash
mkdir -p data
docker run --name new-api -d --restart unless-stopped \
  -p 127.0.0.1:3000:3000 \
  -e TZ=Asia/Shanghai \
  -v "$(pwd)/data:/data" \
  calciumion/new-api:latest
```

Ouvrez [http://localhost:3000](http://localhost:3000) et suivez l'assistant pour créer le compte administrateur. Le répertoire `data` conserve la base SQLite lors du remplacement du conteneur.

### Première requête

1. Ajoutez un canal avec votre clé API amont, ses modèles et son groupe, puis lancez un test du canal.
2. Configurez les prix des modèles et vérifiez que l'utilisateur dispose d'un quota ou d'un abonnement valide.
3. Créez une clé API dans la console, autorisée à accéder au même groupe et aux mêmes modèles.
4. Pour un client compatible OpenAI, utilisez `http://localhost:3000/v1` comme URL de base et la **clé émise par New API**.

Définissez `NEW_API_KEY` dans votre shell avec cette clé, puis listez les modèles accessibles :

```bash
curl --fail-with-body http://localhost:3000/v1/models \
  -H "Authorization: Bearer ${NEW_API_KEY}"
```

Appelez ensuite Responses en remplaçant `your-enabled-model` par un modèle activé qui prend en charge cette interface :

```bash
curl --fail-with-body http://localhost:3000/v1/responses \
  -H "Authorization: Bearer ${NEW_API_KEY}" \
  -H "Content-Type: application/json" \
  -d '{"model":"your-enabled-model","input":"Hello!"}'
```

<a id="deployment"></a>

## Déploiement

### Docker Compose

La [configuration Compose](./docker-compose.yml) du dépôt démarre **New API + PostgreSQL + Redis** par défaut. Elle contient aussi des exemples pour MySQL et une base de journaux ClickHouse distincte.

```bash
git clone https://github.com/QuantumNous/new-api.git
cd new-api
```

Avant de démarrer, modifiez `docker-compose.yml` : remplacez les mots de passe d'exemple de la base et de Redis dans les services et les chaînes de connexion, puis définissez un `SESSION_SECRET` aléatoire et persistant (générable avec `openssl rand -hex 32`). Pour une console HTTPS, définissez `SESSION_COOKIE_SECURE=true` et renseignez son origine HTTPS publique exacte dans `SESSION_COOKIE_TRUSTED_URL`.

```bash
docker compose up -d
docker compose logs -f new-api
```

### Stockage et configuration

| Composant | Options |
| --- | --- |
| Base principale | SQLite, MySQL ≥ 5.7.8 ou PostgreSQL ≥ 9.6 |
| Base de journaux distincte | Configurée avec `LOG_SQL_DSN` ; prend aussi en charge ClickHouse |
| Cache | Redis facultatif et cache mémoire ; partagez Redis si les nœuds doivent partager les limites de débit |
| Plateformes des conteneurs | Linux amd64 / arm64 |

Après le déploiement, visitez `http://localhost:3000` pour commencer.

### Migration depuis new-api (amont)

Vous utilisez déjà `calciumion/new-api` ? Passer à NextRouter ne nécessite **aucune migration de données** — le seul changement est le nom de l'image :

| Élément                       | new-api (amont)                      | nextrouter (fork)                | Impact                         |
| ----------------------------- | ------------------------------------ | -------------------------------- | ------------------------------ |
| **Image Docker**              | `calciumion/new-api:latest`          | `webagentloop/nextrouter:latest` | ✅ Le *seul* changement         |
| **Volume de données**         | `./data:/data` (ou personnalisé)     | `./data:/data` (ou personnalisé) | ✅ Inchangé                     |
| **Fichier SQLite**            | `one-api.db`                         | `one-api.db`                     | ✅ Inchangé                     |
| **Port**                      | `3000`                               | `3000`                           | ✅ Inchangé                     |
| **Variables d'environnement** | `SQL_DSN`, `REDIS_CONN_STRING`, etc. | Mêmes variables                  | ✅ Inchangé                     |
| **Base de données distante**  | MySQL / PostgreSQL                   | MySQL / PostgreSQL               | ✅ Inchangé, données préservées |

```bash
# Arrêter l'ancien conteneur
docker stop new-api && docker rm new-api

# Démarrer avec les mêmes volumes et environnement
docker run --name nextrouter -d --restart always \
  -p 3000:3000 \
  -e TZ=Asia/Shanghai \
  -v ./data:/data \
  webagentloop/nextrouter:latest
```

Pour Docker Compose, remplacez `image: calciumion/new-api` par `image: webagentloop/nextrouter:latest` et exécutez `docker compose up -d`. GORM applique automatiquement les modifications de schéma au premier démarrage — vos données SQLite, MySQL ou PostgreSQL sont préservées intactes.

---

## 📦 Images et déploiement

| Composant | Prérequis |
|------|------|
| **Image** | `webagentloop/nextrouter:latest` |
| **Base de données locale** | SQLite (Docker doit monter le répertoire `/data`) |
| **Base de données distante** | MySQL ≥ 5.7.8 ou PostgreSQL ≥ 9.6 |
| **Moteur de conteneurs** | Docker / Docker Compose |
| **Architecture** | 64 bits uniquement (amd64 / arm64) ; 32 bits non pris en charge |

> [!TIP]
> `latest` est un **tag de version roulant** qui ne change qu'après la réussite d'une publication multi-architecture déclenchée manuellement. Pour un déploiement reproductible et un retour arrière, épinglez un tag immuable tel que `webagentloop/nextrouter:latest-2026.07.16.1`.

> [!WARNING]
> Pour un déploiement multi-machines, vous **devez** définir `SESSION_SECRET` (sinon l'état de connexion est incohérent), et un Redis partagé **doit** définir `CRYPTO_SECRET` (sinon les données ne peuvent pas être déchiffrées).

📖 Pour toutes les variables d'environnement et méthodes de déploiement, consultez les guides amont [Variables d'environnement](https://docs.newapi.pro/en/docs/installation/config-maintenance/environment-variables) et [Installation](https://docs.newapi.pro/en/docs/installation) — ils s'appliquent également à ce fork.

| Variable | Rôle |
| --- | --- |
| `SQL_DSN` | Connexion à la base principale ; SQLite si non définie |
| `LOG_SQL_DSN` | Connexion facultative à une base de journaux distincte |
| `REDIS_CONN_STRING` | Chaîne de connexion Redis |
| `SESSION_SECRET` | Secret d'authentification persistant, identique sur tous les nœuds |
| `CRYPTO_SECRET` | Vaut `SESSION_SECRET` par défaut ; même valeur effective pour les nœuds partageant Redis |
| `SESSION_COOKIE_SECURE` | `true` pour une console HTTPS ; active les cookies de renouvellement Secure et les contrôles stricts d'origine du renouvellement et de la déconnexion |
| `SESSION_COOKIE_TRUSTED_URL` | Obligatoire en mode Secure : origines HTTPS exactes séparées par des virgules, sans chemin ni joker ; à laisser non définie en HTTP local |
| `TRUSTED_PROXIES` | IP/CIDR des proxys de confiance, ou `none` ; à configurer selon votre réseau |

Consultez l'[exemple d'environnement](./.env.example), la [référence des variables](https://docs.newapi.ai/en/docs/installation/config-maintenance/environment-variables) et le [guide des sessions](./docs/authentication.md). Injectez les variables du conteneur avec `environment` ou `env_file` dans Compose ; copier `.env.example` ne suffit pas.

En production, utilisez HTTPS et configurez le proxy inverse pour le streaming et WebSocket. Conservez et sauvegardez les bases et les données montées. Tous les nœuds doivent partager la base principale et les secrets d'authentification ; des Redis distincts ou des limiteurs en mémoire comptent les limites séparément par nœud. Le guide des sessions détaille la propagation selon la topologie.

Choisissez une version précise d'image dans les [versions publiées](https://github.com/QuantumNous/new-api/releases), lisez ses notes et sauvegardez avant toute mise à niveau. Le tag `latest` évolue avec les publications ; évaluez les migrations et la compatibilité de votre installation.

<a id="development"></a>

## Développement et extensions

La documentation amont couvre l'ensemble des fonctionnalités, la référence API et la configuration, et s'applique à NextRouter :

| Catégorie | Lien |
|------|------|
| 🚀 Guide de déploiement | [Installation](https://docs.newapi.pro/en/docs/installation) |
| ⚙️ Configuration | [Variables d'environnement](https://docs.newapi.pro/en/docs/installation/config-maintenance/environment-variables) |
| 📡 Documentation API | [Référence API](https://docs.newapi.pro/en/docs/api) |
| ❓ FAQ | [FAQ](https://docs.newapi.pro/en/docs/support/faq) |

---

## 🔧 Maintenance : suivi de l'amont

NextRouter maintient une branche longue durée `nextrouter` qui fusionne en continu `upstream/main`. Les fonctionnalités spécifiques au fork sont développées sur des branches de fonctionnalité (par ex. `feat/frontend-agent-loop`) puis fusionnées dans `nextrouter`.

Lors de la fusion d'une branche spécifique au fork, la section [Les nouveautés](#-les-nouveautés-de-nextrouter) doit être mise à jour. Le delta exact est toujours dérivable via :

```bash
git log --oneline --no-merges upstream/main..HEAD
```

Voir `AGENTS.md` → *Fork Documentation Maintenance* pour la liste de vérification complète de mise à jour multilingue.
Le backend utilise Go et Gin ; la console utilise React 19, TypeScript, Rsbuild, TanStack et Tailwind CSS 4. Utilisez Bun pour le frontend. Consultez [go.mod](./go.mod) pour la version de référence du langage Go et [Dockerfile](./Dockerfile) pour la chaîne de compilation du conteneur.

Compilez le frontend avant de démarrer le backend, qui intègre `web/dist` :

```bash
# Racine du dépôt
cd web
bun install --frozen-lockfile
bun run build
cd ..
go run .
```

Dans un second terminal, démarrez le serveur de développement frontend :

```bash
cd web
bun run dev -- --port 5173
```

Ouvrez [http://localhost:5173](http://localhost:5173) ; les requêtes API sont relayées vers le backend sur le port 3000. Pour un backend de développement en conteneur, consultez [docker-compose.dev.yml](./docker-compose.dev.yml) et la cible `make dev` du [makefile](./makefile).

| Emplacement | Responsabilité |
| --- | --- |
| `router/`, `middleware/`, `controller/` | Routes HTTP, contrôles d'accès et gestionnaires API |
| `relay/` | Adaptateurs amont et routage des requêtes |
| `service/`, `model/` | Logique métier et persistance |
| [relaykit/](./relaykit/README.md) | Module Go autonome pour les DTO et conversions de protocoles |
| [plugins/tasks/](./plugins/tasks/) | Extensions de tâches JavaScript ; contrat et limites de l'hôte dans [Task Plugin API v1](./pluginkit/v1.md) |
| `web/` | Console web ; voir les [conventions frontend](./web/AGENTS.md) |
| [electron/](./electron/README.md) | Application de bureau et packaging |

Lisez [AGENTS.md](./AGENTS.md) avant de contribuer. Exécutez les vérifications adaptées : `make test` pour les modules Go ; `bun check -b`, `bun run lint`, `bun run test` et `bun run build` dans `web/` pour le frontend. Une modification de RelayKit nécessite aussi `GOWORK=off go build ./...` depuis `relaykit/`.

<a id="documentation"></a>

## Documentation et communauté

| Ressource | Lien |
| --- | --- |
| Documentation officielle | [Guides](https://docs.newapi.ai/en/docs) · [Installation](https://docs.newapi.ai/en/docs/installation) · [Référence API](https://docs.newapi.ai/en/docs/api) |
| Exploration du projet | [DeepWiki](https://deepwiki.com/QuantumNous/new-api) |
| Questions et échanges | [FAQ](https://docs.newapi.ai/en/docs/support/faq) · [Communauté](https://docs.newapi.ai/en/docs/support/community-interaction) |
| Bugs et propositions | [GitHub Issues](https://github.com/QuantumNous/new-api/issues) |
| Vulnérabilités | Signalement privé selon la [politique de sécurité](./.github/SECURITY.md) |

Pour signaler un bug, indiquez la version, le déploiement, les étapes de reproduction et des journaux expurgés des données sensibles. Les contributions à la documentation, aux traductions, aux intégrations et aux tests de régression ciblés sont les bienvenues.

---

## 🤝 Contribuer

Les contributions sont les bienvenues ! Lors de l'ouverture d'une PR qui ajoute ou modifie une fonctionnalité spécifique au fork :

1. Mettez à jour le bloc `<!-- FORK-DELTA -->` dans **toutes** les langues du README (`README.md`, `README.zh_CN.md`, `README.zh_TW.md`, `README.fr.md`, `README.ja.md`) — même structure, seule la langue diffère.
2. Mettez à jour la date `Last verified` dans chaque bloc.
3. Conservez toutes les attributions new-api / QuantumNous, le lien amont et la mention Section 7 AGPLv3.
| Projet | Description |
|------|------|
| [One API](https://github.com/songquanpeng/one-api) | Base du projet original |
| [Midjourney-Proxy](https://github.com/novicezk/midjourney-proxy) | Prise en charge de l'interface Midjourney |

### Outils d'accompagnement

| Projet | Description |
|------|------|
| [new-api-key-tool](https://github.com/Calcium-Ion/new-api-key-tool) | Outil de recherche de quota d'utilisation avec une clé |
| [new-api-horizon](https://github.com/Calcium-Ion/new-api-horizon) | Version optimisée haute performance de New API |

---

## 📜 Licence

Ce projet est sous licence [GNU Affero General Public License v3.0 (AGPLv3)](./LICENSE).

Des termes additionnels s'appliquent au titre de la Section 7 de l'AGPLv3 (voir [`NOTICE`](./NOTICE)). Les versions modifiées **doivent préserver** la mention d'attribution `Frontend design and development by New API contributors.` dans les mentions légales appropriées et dans tout emplacement visible « à propos », légal, pied de page ou attribution présenté par l'interface utilisateur.

Les versions modifiées qui présentent une interface utilisateur doivent également préserver un lien visible vers le projet original : <https://github.com/QuantumNous/new-api>.

Il s'agit d'un projet open source basé sur [One API](https://github.com/songquanpeng/one-api) (licence MIT).

Consultez [NOTICE](./NOTICE) et les [licences tierces](./THIRD-PARTY-LICENSES.md) pour les attributions et les dépendances.

---

## 🙏 Remerciements

NextRouter s'appuie sur le travail des contributeurs de **[new-api](https://github.com/QuantumNous/new-api)** et de **[One API](https://github.com/songquanpeng/one-api)**. Merci à eux.

<div align="center">

[![Star History Chart](https://api.star-history.com/svg?repos=WebAgentLoop/nextrouter&type=Date)](https://star-history.com/#WebAgentLoop/nextrouter&Date)

</div>

---

<div align="center">

<sub>Construit sur [QuantumNous/new-api](https://github.com/QuantumNous/new-api) · Frontend design and development by New API contributors.</sub>

### 💖 Merci d'utiliser New API

Si ce projet vous est utile, bienvenue à nous donner une ⭐️ Étoile！

**[Documentation officielle](https://docs.newapi.ai/en/docs)** • **[Commentaires sur les problèmes](https://github.com/Calcium-Ion/new-api/issues)** • **[Dernière version](https://github.com/Calcium-Ion/new-api/releases)**

<sub>Construit avec ❤️ par QuantumNous</sub>

</div>
