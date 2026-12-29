import type { Text } from "~/locales/pt"

// The key is the English text. What follows a "|" there only tells which meaning it has.
export const fr: Record<Text, string> = {
  "Seekerr does not answer. Is it still running?":
    "Seekerr ne répond pas. Est-il toujours en marche ?",
  "Your sign-in ended. Reload the page to sign in again.":
    "Votre session est terminée. Rechargez la page pour vous reconnecter.",
  "Seekerr answered with {status}": "Seekerr a répondu avec {status}",
  "This part of the page did not load. Seekerr was updated, or is not running.":
    "Cette partie de la page n’a pas pu être chargée. Seekerr a été mis à jour, ou n’est pas en marche.",
  "Loading…": "Chargement…",
  "Not set up yet": "Pas encore configuré",
  Stop: "Arrêter",
  "The history cannot be saved. The log of Seekerr says why.":
    "L’historique ne peut pas être enregistré. Le journal de Seekerr dit pourquoi.",
  "Reload the page": "Recharger la page",
  "Next import {when}": "Prochaine importation {when}",
  "Dry run": "Simulation",
  Importing: "Importation",
  connecting: "connexion",
  "{done} of {total}": "{done} sur {total}",
  "Progress of the list": "Progression de la liste",
  '{path} must be a number, but is "{text}"':
    '{path} doit être un nombre, mais vaut "{text}"',
  Added: "Ajouté",
  "Would add": "Serait ajouté",
  Failed: "Échec",
  "Near miss": "Presque accepté",
  Rejected: "Rejeté",
  "Already there": "Déjà présent",
  Excluded: "Exclu",
  "Added|many": "Ajoutés",
  "Would add|many": "Seraient ajoutés",
  "Failed|many": "Échecs",
  "Near miss|many": "Presque acceptés",
  "Rejected|many": "Rejetés",
  "Already there|many": "Déjà présents",
  "Excluded|many": "Exclus",
  Movie: "Film",
  Series: "Série",
  System: "Système",
  Light: "Clair",
  Dark: "Sombre",
  Blue: "Bleu",
  Teal: "Turquoise",
  Violet: "Violet",
  Rose: "Rose",
  Amber: "Ambre",
  Graphite: "Graphite",
  "Set by {name}.": "Défini par {name}.",
  "Saved, on {site}. Type to replace it":
    "Enregistré, sur {site}. Écrivez pour remplacer",
  "Saved. Type to replace it": "Enregistré. Écrivez pour remplacer",
  "Remove {name}": "Supprimer {name}",
  Remove: "Supprimer",
  "{name} (not in {service})": "{name} (absent de {service})",
  "The choices appear when {service} is connected.":
    "Les choix apparaissent quand {service} est connecté.",
  "Dry run of the list {list}": "Simulation de la liste {list}",
  "Dry run of all lists": "Simulation de toutes les listes",
  "Import the list {list} now": "Importer la liste {list} maintenant",
  "Import all lists now": "Importer toutes les listes maintenant",
  "Import|do it": "Importer",
  "Import now": "Importer maintenant",
  "Import the list {list} now?": "Importer la liste {list} maintenant ?",
  "Import all lists now?": "Importer toutes les listes maintenant ?",
  "What passes your filters is added to Radarr and Sonarr. A dry run shows it first, without changing anything.":
    "Ce qui passe vos filtres est ajouté à Radarr et Sonarr. Une simulation le montre d’abord, sans rien modifier.",
  Cancel: "Annuler",
  "Latest added": "Derniers ajouts",
  "About {title}": "À propos de {title}",
  "Best of the latest": "Le meilleur des derniers",
  Details: "Détails",
  Imports: "Importations",
  Status: "État",
  History: "Historique",
  Settings: "Paramètres",
  Lists: "Listes",
  "What to import": "Quoi importer",
  "Global filters": "Filtres globaux",
  "Radarr and Sonarr": "Radarr et Sonarr",
  "Data services": "Services de données",
  Notifications: "Notifications",
  Schedule: "Planification",
  Documentation: "Documentation",
  Main: "Principal",
  "Lists with mistakes": "Listes avec des erreurs",
  "Profile, theme and language": "Profil, thème et langue",
  "No sign-in": "Sans connexion",
  "Theme, language and version": "Thème, langue et version",
  Mode: "Mode",
  Colour: "Couleur",
  Language: "Langue",
  Save: "Enregistrer",
  Discard: "Abandonner",
  "1 change is not saved": "1 modification n’est pas enregistrée",
  "{count} changes are not saved":
    "{count} modifications ne sont pas enregistrées",
  "Changes that are not saved": "Modifications non enregistrées",
  "In {pages}": "Dans {pages}",
  "Discard what is not saved?": "Abandonner ce qui n’est pas enregistré ?",
  "The settings go back to the ones in the file.":
    "Les paramètres reviennent à ceux du fichier.",
  "Saved. The next import uses it.":
    "Enregistré. La prochaine importation l’utilisera.",
  "Removed: {name}": "Supprimé : {name}",
  "Remove {name} of {service}?": "Supprimer {name} de {service} ?",
  "Its address is removed too, so {service} is no longer used.":
    "Son adresse est aussi supprimée, donc {service} n’est plus utilisé.",
  "This changes the configuration file right away.":
    "Cela modifie tout de suite le fichier de configuration.",
  "Remove the list {list}?": "Supprimer la liste {list} ?",
  "Its settings and filter are deleted from the configuration file right away. What it added stays in Radarr and Sonarr.":
    "Ses paramètres et son filtre sont tout de suite effacés du fichier de configuration. Ce qu’elle a ajouté reste dans Radarr et Sonarr.",
  "Remove rule {n}?": "Supprimer la règle {n} ?",
  "The file changes when you save.":
    "Le fichier change quand vous enregistrez.",
  "no minimum": "sans minimum",
  "below the minimum of {score}": "sous le minimum de {score}",
  "reaches the minimum of {score}": "atteint le minimum de {score}",
  Ratings: "Notes",
  "In {service}": "Dans {service}",
  "It is in the exclusions of {service}.":
    "Il est dans les exclusions de {service}.",
  "Added to {service}": "Ajouté à {service}",
  "Already in {service}": "Déjà dans {service}",
  "It was not added.": "Il n’a pas été ajouté.",
  "Add {title} to {service}": "Ajouter {title} à {service}",
  "Adding…": "Ajout…",
  Add: "Ajouter",
  "Add to {service}": "Ajouter à {service}",
  "More about this title": "Plus sur ce titre",
  "There is no synopsis.": "Il n’y a pas de synopsis.",
  "From {list}, {date}": "De {list}, {date}",
  "dry run": "simulation",
  "Where the scores for your filters come from.":
    "D’où viennent les notes pour vos filtres.",
  "The main one: IMDb, Rotten Tomatoes, Metacritic, Trakt and Letterboxd.":
    "Le principal : IMDb, Rotten Tomatoes, Metacritic, Trakt et Letterboxd.",
  "The backup, for titles that MDBList does not know or when its daily limit is reached. It has no Trakt and Letterboxd.":
    "Le secours, pour les titres que MDBList ne connaît pas ou quand sa limite quotidienne est atteinte. Il n’a ni Trakt ni Letterboxd.",
  "Only needed for lists from these sites.":
    "Nécessaires seulement pour les listes de ces sites.",
  "Charts and lists of The Movie Database.":
    "Classements et listes de The Movie Database.",
  "Charts, watchlists and lists of users.":
    "Classements, listes de suivi et listes d’utilisateurs.",
  "Client ID": "ID client",
  "API key": "Clé d’API",
  "Get a free client ID": "Obtenir un ID client gratuit",
  "Get a free key": "Obtenir une clé gratuite",
  Ready: "Prêt",
  "Needs no key": "Sans clé",
  "Scores and lists of anime.": "Notes et listes d’anime.",
  "Key set": "Clé définie",
  "Key missing": "Clé manquante",
  "Not used": "Non utilisé",
  "IMDb rating": "Note IMDb",
  "0 to 10": "0 à 10",
  "IMDb votes": "Votes IMDb",
  "0 to 100": "0 à 100",
  "0 to 100, with MDBList": "0 à 100, avec MDBList",
  "0 to 5, with MDBList": "0 à 5, avec MDBList",
  "0 to 100, for anime": "0 à 100, pour les anime",
  General: "Général",
  Global: "Global",
  "{value} (global)": "{value} (global)",
  "Minimum ratings": "Notes minimales",
  "What a title needs. Every title must reach the first group. The others only count when a title has that score.":
    "Ce qu’il faut à un titre. Tous doivent atteindre le premier groupe. Les autres ne comptent que si le titre a cette note.",
  "Sites with a score": "Sites avec une note",
  "How many, 0 to 5": "Combien, 0 à 5",
  "Rating of the user": "Note de l’utilisateur",
  "For Letterboxd": "Pour Letterboxd",
  "Genres, length and year": "Genres, durée et année",
  Genres: "Genres",
  "Needs one of these: Drama, Comedy":
    "Il en faut un, en anglais : Drama, Comedy",
  "Excluded genres": "Genres exclus",
  "Has none of these: Horror, Music":
    "Aucun de ceux-ci, en anglais : Horror, Music",
  "Minimum length": "Durée minimale",
  "In minutes": "En minutes",
  "Oldest year": "Année la plus ancienne",
  Rules: "Règles",
  "For everything else, such as Ratings.Imdb < 8 for one genre. An item is rejected when one of the rules is true.":
    "Pour tout le reste, comme Ratings.Imdb < 8 pour un genre. Un titre est rejeté quand une des règles est vraie.",
  "Use the global rules": "Utiliser les règles globales",
  "Use own rules": "Utiliser ses propres règles",
  "This list uses the global rules.":
    "Cette liste utilise les règles globales.",
  "Genres, in English": "Genres, en anglais",
  "Of the release": "De la sortie",
  "Languages, in English": "Langues, en anglais",
  "Movie or series": "Film ou série",
  "Only for series": "Seulement pour les séries",
  "Of a Letterboxd user": "D’un utilisateur de Letterboxd",
  "Scores of IMDb, Rotten Tomatoes and Metacritic":
    "Notes d’IMDb, Rotten Tomatoes et Metacritic",
  "A translation": "Une traduction",
  "ID, such as tt0111161": "ID, comme tt0111161",
  "Not released yet": "Pas encore sorti",
  "Horror with a low rating": "Horreur avec une note basse",
  "Without scores of critics": "Sans notes des critiques",
  "Few votes, unless other sites like it":
    "Peu de votes, sauf si d’autres sites l’aiment",
  "Movies longer than 3 hours": "Films de plus de 3 heures",
  "Not in English": "Pas en anglais",
  "Old series with many seasons": "Séries terminées avec beaucoup de saisons",
  "less than": "inférieur à",
  "at most": "au plus",
  "more than": "supérieur à",
  "at least": "au moins",
  is: "est",
  "is not": "n’est pas",
  "has this text": "contient ce texte",
  "starts with this text": "commence par ce texte",
  and: "et",
  or: "ou",
  genre: "genre",
  language: "langue",
  "this year": "cette année",
  "is one of": "fait partie de",
  "or when": "ou quand",
  "Rule {n}": "Règle {n}",
  "Remove rule {n}": "Supprimer la règle {n}",
  "Add rule": "Ajouter une règle",
  Examples: "Exemples",
  "Reject when": "Rejeter quand",
  Size: "Taille",
  "How many items to read from the start of a list. 100 when empty, and 0 for up to 1000.":
    "Combien de titres lire au début d’une liste. 100 si le champ est vide, et 0 pour aller jusqu’à 1000.",
  Items: "Titres",
  "{count} own": "Propres : {count}",
  "Not tested": "Non testé",
  "Not set up": "Non configuré",
  "Checking…": "Vérification…",
  "Not working": "Ne fonctionne pas",
  Connected: "Connecté",
  Connection: "Connexion",
  Address: "Adresse",
  "After changing it, enter the API key again.":
    "Après l’avoir modifiée, saisissez à nouveau la clé d’API.",
  "In {service}, under Settings, General.":
    "Dans {service}, sous Settings, General.",
  Test: "Tester",
  Works: "Fonctionne",
  "enter the key first": "saisissez d’abord la clé",
  "Testing…": "Test…",
  "Test connection": "Tester la connexion",
  "This can take up to 10 seconds.": "Cela peut prendre jusqu’à 10 secondes.",
  "It works: version {version}, with {count} quality profiles.":
    "Cela fonctionne : version {version}, avec {count} profils de qualité.",
  "Tests what is in this card, also before saving.":
    "Teste ce qui est dans cette carte, même avant d’enregistrer.",
  "New movies": "Nouveaux films",
  "New series": "Nouvelles séries",
  "Quality profile": "Profil de qualité",
  "Choose one": "À choisir",
  "Root folder": "Dossier racine",
  "The only one: {name}": "Le seul : {name}",
  "All episodes": "Tous les épisodes",
  "Future episodes": "Épisodes à venir",
  "Missing episodes": "Épisodes manquants",
  "Existing episodes": "Épisodes existants",
  "First season": "Première saison",
  "Last season": "Dernière saison",
  "Only the pilot": "Seulement le pilote",
  "Recent episodes": "Épisodes récents",
  Nothing: "Rien",
  "IMDb file": "Fichier IMDb",
  "RSS feed": "Flux RSS",
  Movies: "Films",
  "Series|many": "Séries",
  "Movies and series": "Films et séries",
  "Not saved": "Non enregistré",
  Disabled: "Désactivée",
  Enabled: "Activée",
  "Imports skip a disabled list. Its settings stay here.":
    "Les importations ignorent une liste désactivée. Ses paramètres restent ici.",
  "Import the list {list}": "Importer la liste {list}",
  "No address": "Sans adresse",
  "Unknown type": "Type inconnu",
  "Own filter": "Filtre propre",
  "New list": "Nouvelle liste",
  "Name of the new list": "Nom de la nouvelle liste",
  "Name, such as popular": "Nom, comme popular",
  "Add list": "Ajouter la liste",
  "Letters, numbers, - and _": "Lettres, chiffres, - et _",
  "All lists": "Toutes les listes",
  "Remove this list": "Supprimer cette liste",
  Source: "Source",
  "Where the titles come from.": "D’où viennent les titres.",
  Type: "Type",
  Content: "Contenu",
  File: "Fichier",
  "Exported from IMDb, next to the configuration file.":
    "Exporté d’IMDb, à côté du fichier de configuration.",
  "Hidden, because addresses of feeds can have keys.":
    "Masquée, car les adresses des flux peuvent contenir des clés.",
  "Japanese titles": "Titres japonais",
  "Find them in AniList.": "Les chercher dans AniList.",
  Destination: "Destination",
  "How Radarr or Sonarr adds the titles of this list. What is empty comes from their settings.":
    "Comment Radarr ou Sonarr ajoute les titres de cette liste. Ce qui est vide vient de leurs paramètres.",
  "A list with movies and series uses the profile and folder of Radarr and Sonarr.":
    "Une liste de films et séries utilise le profil et le dossier de Radarr et Sonarr.",
  Monitor: "Surveiller",
  "Filter of this list": "Filtre de cette liste",
  "Only fill in what should be different from the {filter}.":
    "Remplissez seulement ce qui doit être différent des {filter}.",
  "global filters": "filtres globaux",
  "In the settings of a channel, under Integrations.":
    "Dans les paramètres d’un salon, sous Intégrations.",
  "Your server, with the token of an application.":
    "Votre serveur, avec le jeton d’une application.",
  "An incoming webhook of a Slack app.":
    "Un webhook entrant d’une application Slack.",
  "The address of your bot, with the ID of the chat.":
    "L’adresse de votre bot, avec l’ID de la discussion.",
  "Movie added": "Film ajouté",
  "One message for each, with its poster":
    "Un message pour chacun, avec son affiche",
  "Series added": "Série ajoutée",
  "Near misses": "Presque acceptés",
  "Titles that were almost added": "Titres qui ont failli être ajoutés",
  Problems: "Problèmes",
  "A list or service stopped or works again":
    "Une liste ou un service s’est arrêté ou refonctionne",
  "Import finished": "Importation terminée",
  "Everything that it added": "Tout ce qu’elle a ajouté",
  "List started": "Liste commencée",
  "For each list, in every import": "Pour chaque liste, à chaque importation",
  "List finished": "Liste terminée",
  "What was added from this list": "Ce qui a été ajouté de cette liste",
  On: "Activé",
  Off: "Désactivé",
  "What to send": "Quoi envoyer",
  "Each service has its own selection. Enter a webhook to turn a service on.":
    "Chaque service a sa propre sélection. Saisissez un webhook pour activer un service.",
  Event: "Événement",
  "{event} to {service}": "{event} vers {service}",
  "Look for near misses": "Chercher les presque acceptés",
  "Titles with only one score that is a bit too low. When this is off, there are no messages about them.":
    "Titres avec une seule note un peu trop basse. Si c’est désactivé, il n’y a pas de messages à leur sujet.",
  "No service is on, so Seekerr sends nothing.":
    "Aucun service n’est activé, donc Seekerr n’envoie rien.",
  "Every few hours": "Plusieurs fois par jour",
  "Every day": "Tous les jours",
  "On some days": "Certains jours",
  Custom: "Personnalisé",
  "Every hour": "Toutes les heures",
  "Every {n} hours": "Toutes les {n} heures",
  Monday: "Lundi",
  Tuesday: "Mardi",
  Wednesday: "Mercredi",
  Thursday: "Jeudi",
  Friday: "Vendredi",
  Saturday: "Samedi",
  Sunday: "Dimanche",
  "How often": "À quelle fréquence",
  "Hours between imports": "Heures entre les importations",
  "Cron expression": "Expression cron",
  "Minute, hour, day of the month, month and day of the week.":
    "Minute, heure, jour du mois, mois et jour de la semaine.",
  Time: "Heure",
  Days: "Jours",
  "Next imports": "Prochaines importations",
  "These are times of the server, which has another time zone than your browser. In Docker, the TZ variable changes it.":
    "Ce sont les heures du serveur, dont le fuseau horaire est différent de celui de votre navigateur. Dans Docker, la variable TZ le modifie.",
  Close: "Fermer",
  Sidebar: "Barre latérale",
  "Toggle Sidebar": "Afficher ou masquer la barre latérale",
  Overview: "Vue d’ensemble",
  "On this page": "Sur cette page",
  "There are no imports yet. Start with a dry run.":
    "Il n’y a pas encore d’importations. Commencez par une simulation.",
  Started: "Début",
  Took: "Durée",
  Results: "Résultats",
  "one title": "un titre",
  "Show less": "Afficher moins",
  "Show all {count}": "Tout afficher ({count})",
  Title: "Titre",
  Result: "Résultat",
  "Every result": "Tous les résultats",
  List: "Liste",
  "Every list": "Toutes les listes",
  "Clear history": "Effacer l’historique",
  "Clear the history?": "Effacer l’historique ?",
  "This removes all imports and their results from Seekerr. What was added stays in Radarr and Sonarr, and the next import starts a new history.":
    "Cela supprime toutes les importations et leurs résultats de Seekerr. Ce qui a été ajouté reste dans Radarr et Sonarr, et la prochaine importation commence un nouvel historique.",
  "{count} times since {date}": "{count} fois depuis le {date}",
  "Show every import": "Afficher toutes les importations",
  Reason: "Raison",
  Import: "Importation",
  "Nothing matches.": "Aucun résultat.",
  Previous: "Précédent",
  Next: "Suivant",
  "Page {page} of {pages}, {total} in total":
    "Page {page} sur {pages}, {total} au total",
  series: "série",
  "The configuration file has mistakes":
    "Le fichier de configuration contient des erreurs",
  "For all lists. Without any value, the IMDb rating must be 7 with 1000 votes.":
    "Pour toutes les listes. Sans aucune valeur, la note IMDb doit être de 7 avec 1000 votes.",
  "Gets the movies that pass your filters.":
    "Reçoit les films qui passent vos filtres.",
  "Minimum availability": "Disponibilité minimale",
  Announced: "Annoncé",
  "In cinemas": "Au cinéma",
  Released: "Sorti",
  Monitored: "Surveillé",
  "Radarr can download new releases of what is added.":
    "Radarr peut télécharger les nouvelles versions de ce qui est ajouté.",
  "Search right away": "Rechercher tout de suite",
  "Gets the series that pass your filters.":
    "Reçoit les séries qui passent vos filtres.",
  "Series type": "Type de série",
  Standard: "Standard",
  Daily: "Quotidienne",
  Anime: "Anime",
  "Season folders": "Dossiers par saison",
  Network: "Réseau",
  "For the calls to all services and lists.":
    "Pour les appels à tous les services et listes.",
  "Timeout of calls": "Délai maximal des appels",
  "Such as 20s.": "Comme 20s.",
  "Retries after a temporary failure":
    "Nouveaux essais après un échec temporaire",
  "The settings of the log and of this page can only be changed in the configuration file.":
    "Les paramètres du journal et de cette page ne peuvent être modifiés que dans le fichier de configuration.",
  "Finish the setup": "Terminer la configuration",
  "Nothing is imported until then. Your changes stay while you go from page to page, so save them at the end.":
    "Rien n’est importé d’ici là. Vos modifications restent quand vous changez de page, enregistrez-les donc à la fin.",
  "Enter the address and API key of one or both. Test the connection, then choose the quality profile.":
    "Saisissez l’adresse et la clé d’API de l’un ou des deux. Testez la connexion, puis choisissez le profil de qualité.",
  "Enter your MDBList key, which is free. The other keys are optional.":
    "Saisissez votre clé MDBList, qui est gratuite. Les autres clés sont facultatives.",
  "There is one list of movies to start with.":
    "Il y a une liste de films pour commencer.",
  "Choose how good a title must be.":
    "Choisissez le niveau exigé pour un titre.",
  "What is missing": "Ce qui manque",
  Name: "Nom",
  "Last import": "Dernière importation",
  Actions: "Actions",
  "Problems of the last imports": "Problèmes des dernières importations",
  "Import of the list {list}": "Importation de la liste {list}",
  "Import of {count} lists": "Importation de {count} listes",
  "Dry run of {count} lists": "Simulation de {count} listes",
  Dismiss: "Masquer",
  "Update the file": "Mettre à jour le fichier",
  "Corrects the old settings and keeps your values. The file from before is saved next to it, with the ending .bak.":
    "Corrige les anciens réglages et garde vos valeurs. Le fichier précédent est conservé à côté, avec la terminaison .bak.",
  "this update would also change other settings, so make it in the file":
    "cette mise à jour modifierait aussi d’autres réglages, faites-la donc dans le fichier",
  "Check the configuration": "Vérifiez la configuration",
  movie: "film",
  "movies and series": "films et séries",
  "Since {date}": "Depuis le {date}",
  "In the last 7 days": "Ces 7 derniers jours",
  Services: "Services",
  "Connecting…": "Connexion…",
  "Check {service} again": "Vérifier à nouveau {service}",
  "Version {version}": "Version {version}",
  Never: "Jamais",
  "IMDb votes {score} is below {minimum}":
    "Votes IMDb : {score}, sous {minimum}",
  "IMDb rating {score} is below {minimum}":
    "Note IMDb : {score}, sous {minimum}",
  "Metacritic {score} is below {minimum}":
    "Metacritic : {score}, sous {minimum}",
  "Rotten Tomatoes {score} is below {minimum}":
    "Rotten Tomatoes : {score}, sous {minimum}",
  "Trakt {score} is below {minimum}": "Trakt : {score}, sous {minimum}",
  "Letterboxd {score} is below {minimum}":
    "Letterboxd : {score}, sous {minimum}",
  "AniList {score} is below {minimum}": "AniList : {score}, sous {minimum}",
  "user rating {score} is below {minimum}":
    "note de l’utilisateur : {score}, sous {minimum}",
  "runtime {score} is below {minimum}": "durée : {score}, sous {minimum}",
  "year {score} is below {minimum}": "année : {score}, avant {minimum}",
  "{count} sites have a score, less than {minimum}":
    "sites avec une note : {count}, moins de {minimum}",
  "none of the wanted genres": "aucun des genres voulus",
  "excluded genre {genre}": "genre exclu : {genre}",
  "rule: {rule}": "règle : {rule}",
  "rule failed: {rule}": "la règle a échoué : {rule}",
  "no clear match in {service}": "pas de correspondance claire dans {service}",
  "list {list}: {message}": "liste {list} : {message}",
  "some titles wait for the next import, because {message}":
    "certains titres attendent la prochaine importation, car {message}",
  "{service} refused the request: {message}":
    "{service} a refusé la demande : {message}",
  "its daily limit is reached": "sa limite quotidienne est atteinte",
  "too many calls in a short time": "trop d’appels en peu de temps",
  "stopped before the end": "arrêtée avant la fin",
  "skipped, because its library is not available":
    "ignorée, car sa bibliothèque n’est pas disponible",
  "looking in {service}: {message}": "recherche dans {service} : {message}",
  "{service} rejected the API key": "{service} a rejeté la clé d’API",
  "{service} has no quality profile {name}, choose one of: {names}":
    "{service} n’a pas le profil de qualité {name}, choisissez parmi : {names}",
  "{service} does not have the root folder {name}, only: {names}":
    "{service} n’a pas le dossier racine {name}, seulement : {names}",
  "set the rootFolder of {service} to one of: {names}":
    "définissez le rootFolder de {service} parmi : {names}",
  "calling {address}: {message}": "appel à {address} : {message}",
  "{address} returned {status}": "{address} a répondu avec {status}",
  "{address} returned a web page instead of data, check the URL":
    "{address} a renvoyé une page web au lieu de données, vérifiez l’URL",
  "invalid URL, it must look like http://host:port/":
    "URL invalide, elle doit ressembler à http://host:port/",
  "the URL does not belong to {service}": "l’URL n’est pas celle de {service}",
  "an import is already running": "une importation est déjà en cours",
  "finish the configuration first": "terminez d’abord la configuration",
  "invalid schedule: {message}": "planification invalide : {message}",
  "the schedule {cron} never happens":
    "la planification {cron} n’arrive jamais",
  "nothing was added": "rien n’a été ajouté",
  "this title is no longer in the history":
    "ce titre n’est plus dans l’historique",
  "only near misses can be added":
    "seuls les presque acceptés peuvent être ajoutés",
  "the list {list} no longer exists, so its settings are unknown":
    "la liste {list} n’existe plus, ses paramètres sont donc inconnus",
  "the list {list} is disabled": "la liste {list} est désactivée",
  "all lists are disabled": "toutes les listes sont désactivées",
  "there is no list with that name": "il n’y a pas de liste avec ce nom",
  "this host name is not allowed, add it to web.hosts in the configuration":
    "ce nom d’hôte n’est pas autorisé, ajoutez-le à web.hosts dans la configuration",
  "the configuration file changed in the meantime, reload the page":
    "le fichier de configuration a changé entre-temps, rechargez la page",
  "enter the address and the API key first":
    "saisissez d’abord l’adresse et la clé d’API",
  "enter {service}apiKey again to change the address":
    "saisissez à nouveau {service}apiKey pour changer l’adresse",
  "{setting} is set by the environment variable {name}":
    "{setting} est défini par la variable d’environnement {name}",
  "{setting} cannot be changed here": "{setting} ne peut pas être modifié ici",
  "{setting} has a value of the wrong type":
    "{setting} a une valeur du mauvais type",
  "the name {name} can only have letters, numbers, - and _":
    "le nom {name} ne peut avoir que des lettres, des chiffres, - et _",
  "problems in {file}:": "problèmes dans {file} :",
  "configure services.radarr, services.sonarr or both":
    "configurez services.radarr, services.sonarr ou les deux",
  "services.radarr needs both url and apiKey":
    "services.radarr a besoin de url et de apiKey",
  "services.sonarr needs both url and apiKey":
    "services.sonarr a besoin de url et de apiKey",
  "services.mdblist.apiKey is missing, get a free key at https://mdblist.com/preferences/#api (or set services.omdb.apiKey)":
    "services.mdblist.apiKey manque, obtenez une clé gratuite sur https://mdblist.com/preferences/#api (ou définissez services.omdb.apiKey)",
  "services.http.timeout must be more than zero, such as 20s":
    "services.http.timeout doit être supérieur à zéro, comme 20s",
  "importer.lists needs at least one list":
    "importer.lists a besoin d’au moins une liste",
  "importer.lists.{list} has movies and series, so make a list for each to set quality or rootFolder":
    "importer.lists.{list} a des films et des séries, créez donc une liste pour chacun afin de définir quality ou rootFolder",
  "importer.lists.{list} is only for series":
    "importer.lists.{list} est seulement pour les séries",
  "{setting} is {value}, but must be one of: {names}":
    "{setting} vaut {value}, mais doit être parmi : {names}",
  "it has {type} items, but {service} is not configured":
    "elle a des titres de type {type}, mais {service} n’est pas configuré",
  "importer.nearMisses does nothing without a notification service that has the NEAR_MISSES event":
    "importer.nearMisses ne fait rien sans un service de notification qui a l’événement NEAR_MISSES",
  "minTrakt and minLetterboxd do nothing without services.mdblist.apiKey":
    "minTrakt et minLetterboxd ne font rien sans services.mdblist.apiKey",
  "{setting} is no longer needed, seekerr reads release names itself":
    "{setting} n’est plus nécessaire, Seekerr lit lui-même les noms des versions",
  '{setting} was replaced by "importer.nearMisses", which needs no rules':
    '{setting} a été remplacé par "importer.nearMisses", qui n’a pas besoin de règles',
  "{setting} is not a known setting, check the spelling":
    "{setting} n’est pas un paramètre connu, vérifiez l’orthographe",
  "{setting} is now {name}": "{setting} est maintenant {name}"
}
