# Web interface

`seekerr cron` can serve a page that shows what the imports do, and where you can change the settings. The pictures here
have sample data.

![The status page](images/status.png)

## Turn it on

The page is off by default. Turn it on in the configuration file, and restart `seekerr cron`:

```yaml
web:
  enabled: true
  listen: ":8484"
```

Then open port 8484 of that computer, such as `http://192.168.1.100:8484`. With Docker, remove the `#` before `ports`
and `SEEKERR_WEB_ENABLED` in [docker-compose.yml](../docker-compose.yml).

When the configuration does not exist yet, or has mistakes, the page shows what is missing. Nothing is imported until you
save a complete one.

> **The page has no sign-in.** Everybody who can open it can start imports and change the settings. Use it only in a
> network that you trust, and never open the port to the internet. To use it from outside, [add a sign-in](sign-in.md).

The menu has this documentation too, for the version that you use. The version is at the end of the
menu at the bottom of the sidebar, with a link to Seekerr on GitHub.

## Status

- **At the top**, on every page: when the next import starts, or the progress of the one that is running. **Dry run** shows
  what an import would do, without adding anything. **Import now** adds what passes your filters. **Stop** ends an import.
- **Problems of the last imports**: each list shows the ones of its own last import, until an import or dry run of that list
  works. **Dismiss** hides them in this browser until there is a new one.
- **Check the configuration**: settings with a mistake or an old name. **Update the file** corrects the old ones and keeps your
  values. The file from before is saved next to it, with the ending `.bak`.
- **Added**: how many titles the last 100 imports added.
- **Radarr** and **Sonarr**: if they work, and their version. The arrow checks them again.
- **Ratings**: the services that give the ratings.
- **Latest added**: the newest titles. The big card has the one with the best IMDb rating. Choose a poster for its details.
- **Lists**: the last import of each list, with its results or its error. A list can also run alone here. Its name opens its
  settings.

## History

The last 100 imports, and what happened to each title.

![The history, with a table of titles](images/history.png)

Every import checks the same titles again. A title with the same result in the same list has one row, with the newest import,
and how many times it happened. When the result changes, there is a new row.

Choose the date of an import to only see its titles. You can also search by title, and filter by type (movies or series),
result or list.

**Clear history** removes all imports and their results, also from the status page. It does not change Radarr or Sonarr.

| Result | Meaning |
| --- | --- |
| Added, Would add | It passed the filters. A dry run would add it |
| Near miss | Only one score was a bit too low, see [near misses](filters.md#near-misses) |
| Rejected | It did not pass the filters, or Radarr or Sonarr do not know it. The reason is next to it |
| Already there | It is in Radarr or Sonarr |
| Excluded | It is in the exclusions of Radarr or Sonarr, often because you deleted it |
| Failed | Something went wrong, and the next import tries again |

The colours of the ratings compare them with the filter of the list:

- **Green** reaches the minimum.
- **Red**, with an arrow, is below the minimum.
- **Grey** has no minimum.

They use the current settings, so they can differ from an old result. They do not know your [rules](filters.md#rules).
`RT` is Rotten Tomatoes, `MC` is Metacritic and `LB` is Letterboxd. Titles that are already there have the ratings that
Radarr and Sonarr know. A title without ratings was rejected before Seekerr asked for them, or is excluded.

Choose a title to see its synopsis, ratings, reason, and links to IMDb, TMDB, TheTVDB, Trakt, Letterboxd and MDBList:

![The details of a title](images/title.png)

A near miss has a button to add it to Radarr or Sonarr after all, in the table and in its details. It uses the quality, folder
and other settings of its list, but not the filter. Titles that are excluded or already there are not added.

## Global filters

What a title needs, for all lists. Movies and series have their own.

![The filters](images/filters.png)

- **Minimum ratings**: every title must reach the first group. The others only count when a title has that score.
- **Genres, length and year**
- **Rules**: for everything else. A title is rejected when one of them is true. See [rules](filters.md#rules). The editor suggests
  what can come next, and shows mistakes while you type. **Examples** has some to start with.
- **Size**: how many titles to read from the start of each list.

## Lists

A card for each list. Choose one to change it, or write a name in **New list** to add one.

The switch of a card disables or enables its list right away, without **Save**. Imports skip a disabled list, also a dry run, and
its settings stay. You can still add its [near misses](filters.md#near-misses) from the history.

![The cards of the lists](images/lists.png)

![The settings of a list](images/list.png)

- **Source**: the type, if it has movies, series or both, and the address. See [all types](lists.md#types).
- **Destination**: the quality profile, root folder and, for series, what to monitor. **General** uses the ones of
  Radarr or Sonarr.
- **Filter of this list**: only what should be different from the global filters. An empty field shows the global value.

## Radarr and Sonarr

![The settings of Radarr and Sonarr](images/libraries.png)

- **Test connection** tries what is in the card, also before you save it.
- After changing the address, enter the API key again. Otherwise somebody could send your key to another server.
- The quality profiles and root folders come from Radarr and Sonarr. While they do not answer, you can type the name.
- **Search right away** starts a search for each new title. Without it, Radarr and Sonarr wait for new releases.

## Data services

The keys of the services with ratings and lists, and if one that you need is missing. See
[where to get the keys](configuration.md#keys). **Test** tries the key next to it, also before you save it. It makes one call, which
counts for the daily limit.

![The data services](images/services.png)

## Notifications

Enter the [webhook](notifications.md#webhooks) of a service to turn it on, and choose what it sends in the table.

![The notification services and their events](images/notifications.png)

The last event of a service cannot be removed, because a service without events gets all of them. Remove the webhook to
turn it off.

## Schedule

When to import, and how long to wait for other services. **How often** has these choices:

- **Every few hours**, from every hour to every 12 hours
- **Every day**, at a time
- **On some days** of the week, at a time
- **Custom**, for everything else, with a [cron expression](configuration.md#schedule)

The page shows the next imports before you save. The times are the ones of the server. When they are not right, set the `TZ`
variable in Docker, such as `TZ: Europe/Lisbon`.

![The schedule](images/schedule.png)

## Saving changes

What you edit is only used after **Save**. A yellow bar at the bottom shows how many changes are not saved and on which pages,
also when you go to another page. The menu has a dot next to these pages. **Save** checks the changes first, and **Discard** goes
back to the saved settings.

Removing a list, key or webhook asks first, and then changes the file right away, without **Save**. Your other changes stay as
they are. Rules are part of a filter, so removing one needs **Save**.

- The changes go to the configuration file, which keeps its comments. They work from the next import on, without a restart.
- The file from before is next to it, and ends in `.bak`.
- When somebody changed the file in the meantime, the page asks you to load it again.
- Settings that come from [environment variables](configuration.md#environment-variables) are locked.
- The settings in `web` and `logger` can only be changed in the file, followed by a restart.

## Theme, language and phones

The menu at the bottom of the side bar has the theme: light, dark or the one of your system, in six colours. It starts with blue.
Each browser remembers its own.

The same menu has the language: English, French or Portuguese. It starts with the one of your browser. This documentation has it
too. The log, the notifications, the names of genres and some rare errors are always in English.

On a phone, the button at the top left opens the menu.

<img src="images/phone.png" alt="The status page on a phone" width="300">

## Privacy and safety

- The page never shows keys, webhooks and addresses of feeds. It can only replace them.
- Your browser loads the posters from TMDB, TheTVDB and Amazon (for IMDb), which can see your IP address.
- When you give the page a name in a proxy, add the name to `web.hosts`. Other names are refused.
- Behind a [proxy with sign-in](sign-in.md), the menu shows who you are, from the headers `Remote-User`, `Remote-Name` and
  `Remote-Email`. The name is only shown, it gives no permissions.
