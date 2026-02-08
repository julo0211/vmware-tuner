# Code Review: vmware-tuner

## 1. Vue d'ensemble
Le projet est un outil CLI écrit en **Go** (v1.19+) pour optimiser les machines virtuelles Linux sur VMware. Il utilise `cobra` pour la CLI et une structure monolithique pour la logique.

## 2. Points Forts
*   **Fonctionnalités :** Couvre bien les besoins d'admin sys (disque, réseau, kernel).
*   **Backup/Rollback :** Le système de backup basé sur un manifeste JSON (`backup.go`) est plus robuste que des scripts shell.
*   **Sécurité :** Vérification root et détection VMware présentes.
*   **Mode Offline :** Bonne gestion de la connectivité pour les environnements Air-Gap.

## 3. Points Faibles et Risques (Critique 🔴)
*   **Tests Absents :**
    *   Un seul test (`utils_test.go`) pour `IsVMware`.
    *   **Aucun test** pour la logique critique (disque, réseau, backup).
    *   La CI (`build.yml`) **n'exécute pas les tests** (`go test` absent).
*   **Architecture Monolithique :**
    *   Tout le code est dans `internal/tuner`. Difficile à maintenir.
    *   `main.go` contient trop de logique d'interface.
*   **Qualité du Code :**
    *   Chemins en dur (`/root/.vmware-tuner-backups`).
    *   Mélange Anglais/Français dans les logs et l'UI.
    *   Utilisation directe de `exec.Command` (rend le code difficilement testable).
    *   Gestion d'erreurs parfois laxiste (erreurs juste affichées, pas bloquantes).
*   **Configuration CI :**
    *   Linter configuré avec `continue-on-error: true` (inutile).
    *   Configuration linter écrasée à la volée dans le workflow.

## 4. Recommandations
1.  **Ajouter des Tests Unitaires :** Priorité absolue, surtout pour `disk.go` et `backup.go`.
2.  **Corriger la CI :** Ajouter `go test ./...` et rendre le linter bloquant.
3.  **Refactoriser :** Découper `internal/tuner` en sous-packages (`disk`, `net`, `backup`) et abstraire les appels système via une interface.
4.  **Standardiser la Langue :** Passer tout en Anglais ou tout en Français.
5.  **Configuration :** Rendre le chemin de backup configurable via flag ou env var.

**Conclusion :** Outil prometteur et fonctionnel, mais pas encore "Enterprise Ready" en termes de maintenabilité et de fiabilité (manque de tests).
