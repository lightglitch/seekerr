# Unraid

You need version 2 of Seekerr, Radarr or Sonarr, and a [free MDBList key](https://mdblist.com/preferences/#api).

## Install

1. Open the terminal of Unraid and download the template:

   ```sh
   wget -O /boot/config/plugins/dockerMan/templates-user/my-seekerr.xml \
     https://raw.githubusercontent.com/lightglitch/seekerr/master/unraid/seekerr.xml
   ```

2. In Unraid, open **Docker**, then **Add Container**, and choose **seekerr** in **Template**.
3. Check the port and the appdata folder, and choose **Apply**.
4. Choose the icon of Seekerr, then **WebUI**.

## Set it up

The page shows what is missing. Nothing is imported until you save.

1. **Radarr and Sonarr**: enter the address and API key of one or both, such as `http://192.168.1.100:7878`. `localhost` does
   not work, because that is the container itself. Choose **Test connection**, then the quality profile and root folder.
2. **Data services**: enter the MDBList key. A key of OMDb is a good backup.
3. **Global filters** and **Lists**: there is one list of movies to start with. Remove it if you only use Sonarr, and add a
   list of series.
4. Choose **Save** at the bottom.
5. Choose **Dry run** at the top. The [history](web-interface.md#history) then shows what an import would add.

After this, it imports every two hours. You can choose other hours or days in **Schedule**.

> **The page has no sign-in.** Do not open its port to the internet. See [how to add a sign-in](sign-in.md).

## Upgrading from version 1

1. Make a copy of `/mnt/user/appdata/seekerr`.
2. Download the template as above. It adds the port, the web interface and the owner of the files to the container.
3. In **Add Container**, choose the new template. Set the same appdata folder and name as before, so that Unraid replaces the
   old container.
4. Read [what changed](migrating-to-v2.md). The configuration still works, and the page shows its mistakes.

## Good to know

- The files belong to `nobody` and `users`, as with other containers. Change `PUID` and `PGID` in the advanced view for another
  user. Seekerr changes the owner of everything in its appdata folder when it starts.
- Unraid gives the container its time zone, which the schedule uses.
- For a command such as `seekerr check`, choose the icon of Seekerr, then **Console**.
- The configuration has your keys, so be careful when you share the appdata folder.
