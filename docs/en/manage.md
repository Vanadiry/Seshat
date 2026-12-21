# Managing Data

> This document is machine-translated from the Chinese original. [中文](../manage.md)

## Tracker

A Tracker is a list of entry IDs used for batch fetching and refreshing.

On the "Manage Data" page, enter a Tracker ID in the "Specify Tracker" input box, then click the plus button on the right to create it.  
You can also create a TOML or JSON file yourself in the supported format.

After creating a Tracker, manually write the IDs you want to fetch into the `ids` section.  
You can then fetch them on the "Manage Data" page.

Seshat maintains the following two Trackers. Manually editing them is not recommended:

- `_seshat.json`: entries fetched using "Specify IDs".
- `user.json`: entries rebuilt using "Sync Collections to Tracker".

## Management

### Fetch

Source:

- New IDs across all Trackers: IDs missing from the local index or with incomplete core files
- All Trackers: IDs from all Trackers
- Specify Tracker: select Trackers or enter IDs in the input box
- Specify IDs: manually enter anime IDs
- Entries existing locally: all entries in the local index

Detail data:

- Fill missing: only process entries that are missing or incomplete locally
- Full download and overwrite: fetch again and overwrite existing detail data

Images:

- Skip
- Fill missing
- Full download and overwrite

Character and person albums:

- Skip
- Fill missing
- Full download and overwrite

You can combine the desired data freely.  
For "Detail Data", "Images", and albums, choose "Full download and overwrite" on the first fetch.

### Upstream ID Search

The right side of the "Manage Data" page provides upstream ID search, which connects to `base_url` in the configuration.  
After searching, click the plus button to the right of a result to append its ID to the "Specify IDs" input box. You can add multiple IDs in a row.  
After adding them, choose the detail data and image strategy on the left, then start fetching.

### Data Bundle

The Data Bundle section on the "Manage Data" page lets you import or export data.

Export generates a `.tar` file written to `SESHAT_HOME/exports/`, and you can enter an optional description.  
Export includes locally stored entries, characters, persons, images, and album photos.

Import is limited to 1 GiB, overwrites files with the same name, and rebuilds the index.  
Import occupies the task slot; other fetch and rebuild operations cannot run at the same time.

### User Data

Refresh User Data downloads your avatar, basic info, and collections from Bangumi.  
Sync Collections to Tracker creates a Tracker named `user.json` from the current collection list.

### Danger Zone

- Rebuild Index: read local JSON and rebuild the index directory and image index
- Rebuild ELO: recalculate ratings from local ELO match history
- Clean Orphaned Data: scan and remove local data not referenced by Trackers or retained entries
- Rebuild All: delete everything in `data` except `user`, then rebuild completely from Trackers (your ELO data is not deleted)

### Task Progress

Tasks run in the background, with progress notifications in the bottom-right corner. After switching pages, the notification reconnects.

The "Manage Data" page shows a blurred overlay while the top bar remains clickable. The overlay lets you view progress and abort the task.  
Aborting a task interrupts the current operation; already completed data is retained.

## Backup

Seshat relies entirely on the IDs recorded in Trackers to fetch data.  
Usually you only need to back up the `tracker` folder in the main directory. If you use ELO ratings, also back up `user/elo/history.json`.  
With these files, Seshat can rebuild your content.

For complete data control, backing up the entire main directory is recommended.  
This lets you reproduce stored records while fully offline.
