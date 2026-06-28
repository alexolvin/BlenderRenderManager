# Blender Render Manager
[![GitHub release](https://img.shields.io/github/v/release/alexolvin/BlenderRenderManager?include_prereleases&style=flat-square)](https://github.com/alexolvin/BlenderRenderManager/releases)
[![Go Report Card](https://goreportcard.com/badge/github.com/alexolvin/BlenderRenderManager)](https://goreportcard.com/report/github.com/alexolvin/BlenderRenderManager)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

[English](README.md) &nbsp;|&nbsp; [Українська](README.ua.md) &nbsp;|&nbsp; [Русский](README.ru.md) &nbsp;|&nbsp; [Čeština](README.cz.md)

**Gestionnaire de rendu par lots intelligent pour Blender**

Blender Render Manager est un outil haute performance conçu pour automatiser et optimiser le rendu dans Blender via l'interface en ligne de commande (CLI). L'application implémente un mécanisme de « copie intelligente » qui saute les images inutiles et réduit considérablement le temps de rendu pour les animations avec des segments statiques ou semi-statiques.

![Interface de l'application](screenshot.png)

## 🚀 Fonctionnalités principales

*   **Gestion des profils** — créez et sauvegardez un nombre illimité de profils avec des paramètres uniques (chemins, plages, formats).
*   **Schémas de rendu intelligents** — choisissez parmi 10+ modèles optimisés (par exemple, rendre chaque 2ème image, copier la précédente pour les autres).
*   **Détection automatique de la plage d'images** — obtention de `start`/`end` directement depuis `.blend` via l'exécution en arrière-plan de Python.
*   **Formats haute fidélité** — PNG, JPEG, TIFF, EXR, OpenEXR Multilayer.
*   **Copie intelligente des images** — les images sautées sont automatiquement comblées par une copie de la dernière image rendue.
*   **Renommer ou Écraser** — en cas de conflit de nom : écraser ou ajouter un suffixe.
*   **Sauvegarde de l'état de la fenêtre** — la taille et la position de la fenêtre sont mémorisées entre les sessions.
*   **Icônes selon le thème** — bascule automatique entre les modes clair et sombre.
*   **Arrêt automatique du PC** après l'achèvement de toutes les tâches.
*   **Entièrement autonome** — un seul fichier `.exe` sans dépendances.
*   **Multiplateforme** — Go + Fyne pour des hautes performances et un aspect natif.

## 🏗 Architecture et modules

Le projet se compose de deux couches : **Core** (logique métier) et **GUI** (interface utilisateur).

### 🛠 Modules du noyau (`/core`)

| Module | Description |
|:-------|:-----|
| `blender.go` | Orchestre la CLI Blender : rendu en arrière-plan (`-b`), extraction de métadonnées via Python (`--python-expr`) |
| `scheme_parser.go` | Le « cerveau » du rendu intelligent. Analyse les schémas `"1"`, `"2.5"`, `"3.5"` en une séquence déterministe d'actions `render` et `copy` |
| `profile.go` & `config.go` | Gère l'état persistant de l'application — profils, taille de fenêtre, chemin Blender — tout est sauvegardé dans `BlenderRenderManager.json` |
| `process_*.go` | Logique dépendante de la plate-forme pour le lancement de processus et les boîtes de dialogue de fichiers (Windows vs Linux) |

### 🎨 GUI (`/gui`)
Interface sur le framework **Fyne** — moderne, avec accélération GPU.

| Module | Description |
|:-------|:-----|
| `mainwindow.go` | Fenêtre principale : liste des profils, progression en temps réel, journal |
| `task_dialog.go` | Boîte de dialogue modale pour la création et l'édition de profils |
| `settings.go` | Paramètres globaux — chemin Blender, formats par défaut, thème |
| `sysfont_*.go` | Détection de la police système dépendante de la plate-forme |

## 📖 Comment utiliser

1. Lancez `BlenderRenderManager` (ou `BlenderRenderManager.exe` sous Windows)
2. Créez ou sélectionnez un profil
3. Configurez :
   - Plage d'images (ou **« Get from Blend file »** pour la détection automatique)
   - Schéma de rendu
   - Chemin vers `.blend`
   - Dossier de sortie
   - Modèle de nom de fichier (par exemple, `Test [0000]`)
   - Format de sortie
4. Cliquez sur **« Start Rendering »**

L'application ne rend que les images requises via la CLI Blender et remplit automatiquement les images sautées en copiant la dernière image rendue.

## ⚙️ Schémas de rendu

| Schéma | Description |
|:------|:-----|
| `1` | Chaque image |
| `2` | Chaque 2ème image (0→1→2→…) |
| `2.5` | Rend 2 images, saute 1 (0→1→2, 3→4, …) |
| `3` | Chaque 3ème image |
| `3.5` | Rend 3 images, saute 1 |
| `4` | Chaque 4ème image |
| `4.5` | Rend 4 images, saute 1 |
| `5` | Chaque 5ème image |
| `5.5` | Rend 5 images, saute 1 |
| `6` | Chaque 6ème image |
| `6.5` | Rend 6 images, saute 1 |
| `8` | Chaque 8ème image |
| `10` | Chaque 10ème image |

## 🛠 Compiler à partir du code source

### Prérequis
- [Go](https://golang.org/dl/) 1.20+
- [Blender](https://www.blender.org/download/) 3.x – 5.x

### Windows
```cmd
git clone https://github.com/alexolvin/BlenderRenderManager.git
cd BlenderRenderManager
build.bat
```
Pour une version propre : `build-release.bat`
> *Nécessite Go + GCC (MinGW-w64) dans le PATH.*

### Linux (Ubuntu 24.04 / AlmaLinux 9.7)

1. **Dépendances :**

   **Ubuntu/Debian :**
   ```bash
   sudo apt-get install -y build-essential libx11-dev libxcursor-dev \
       libxrandr-dev libxrender-dev libxi-dev libgl1-mesa-dev zenity
   ```

   **AlmaLinux/RHEL/CentOS :**
   ```bash
   sudo dnf install -y gcc make libX11-devel libXcursor-devel \
       libXrandr-devel libXrender-devel libXi-devel mesa-libGL-devel zenity
   ```

2. **Compilation :**
   ```bash
   git clone https://github.com/alexolvin/BlenderRenderManager.git
   cd BlenderRenderManager
   ./build.sh
   ```
   Pour une version minimale : `./build-release.sh`

3. **Lancement :**
   ```bash
   ./BlenderRenderManager
   ```

> **Note :** `zenity` est utilisé pour les boîtes de dialogue natives sous Linux. S'il n'est pas installé, l'application bascule automatiquement vers les boîtes de dialogue Fyne.

## 📄 Configuration

L'application crée un `BlenderRenderManager.json` à côté du fichier exécutable :

```json
{
  "blender_path": "C:\\Program Files\\Blender Foundation\\Blender 4.0\\blender.exe",
  "theme": "Dark",
  "profiles": [
    {
      "name": "Project Alpha",
      "blend_file": "scenes/main.blend",
      "output_path": "render/alpha/",
      "scheme": "\"2\" every 2nd frame",
      "format": "Multilayer High Range Format (EXR-ML)"
    }
  ]
}
```

## 🧠 Logique de copie intelligente

Au lieu de rendre chaque image, le gestionnaire rend une « image clé » et la copie pour les suivantes conformément au **schéma**. Idéal pour :

- L'animation 2D (« on twos », « on threes »)
- Les aperçus des mouvements de caméra lents
- La réduction de la charge du GPU pour les séquences non critiques

## 🐍 Intégration Python

Pour obtenir la plage d'images sans ouvrir l'interface Blender, un script Python léger est exécuté :

```python
import bpy; scene = bpy.context.scene; print(f"___FR___{scene.frame_start}|{scene.frame_end}___FR___")
```

La sortie est capturée et analysée dans Go pour pré-remplir la configuration.

## 📜 Licence

MIT — voir [LICENSE](LICENSE).

---
*Créé avec ❤️ pour la communauté Blender*