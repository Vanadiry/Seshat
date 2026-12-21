# Browsing and Rating

> This document is machine-translated from the Chinese original. [中文](../usage.md)

## Anime, Characters, Persons

### Anime Details

Click an anime poster to open its detail page. This page shows the summary, basic information, episodes, tags, main characters, related entries, and poster.  
If you were previously a Bangumi user, this interface should feel familiar.

Click a tag to view all anime with that tag. Click Tags in the top bar to view all locally collected tags.

"Related Entries" on the detail page are not fetched proactively. Seshat only fetches entries you explicitly specify.

Above the rating card, you can switch to detailed lists of episodes, characters, and staff.  
Clicking a related character or person opens their detail page.

#### Displaying Your Bangumi Data

If you maintain your data on Bangumi, enter your ID in "Bangumi User ID" on the Settings page.

After saving, click "Refresh User Data" on the "Manage Data" page to display your account data.  
For example, your anime ratings and status marks.

If you need to change an anime's rating or status, go directly to Bangumi, make the change, then return to Seshat and "Refresh User Data" again.  
Seshat does not sync your data back to Bangumi, because Seshat is designed primarily for offline use.

### Character and Person Details

These two pages share the same layout and show the summary, basic information, poster, and photo album.  
The character page shows appeared anime and CVs. The person page shows which characters they played in which anime, as well as entries they worked on.

Click Characters or Persons in the top bar to view all locally collected content.

## Search

Click Search in the top bar or press `/` to open the search page.  
Search scans all locally stored data to match keywords.

Search time depends on filters and local data volume. It is usually fast, but may take a few seconds with a lot of data.

## Rating

This is a local Seshat feature. Once you have fetched more than 2 anime, you can rate them.

Rating uses the standard ELO mechanism, with an initial score of 1500 for all entries.  
Each comparison randomly presents two anime, and you choose the one you think is better. The more comparisons you make, the more accurate the statistics become.  
You can view the final results on the "Stats" page.

### ELO Exclude List

If you do not want certain entries to appear in rating pairs, edit `user/elo/exclude.toml` in the main directory:

```toml
ids = [184740, 123456]
```

Multiple lines and comma separators are supported, in the same format as Trackers. Refresh the rating page after editing for the change to take effect.

### Deleting Rating Records

Delete the corresponding records in `user/elo/history.json` in the main directory, then rebuild ELO.

## Stats

Entry statistics record the number of entries in each local category.

Rating statistics are sorted by ELO score by default; entries without a score are not shown.  
You can adjust the display using the sort and display settings next to the heading.

The percentage next to an ELO score is the entry's rank position among all local ELO scores.

## Settings

Title display controls the content of page headings. Most pages support this setting.  
The default is original title first: the main heading is the original title and the subtitle is Chinese. When set to Chinese first, the two swap positions.

Entry name highlighting controls whether entries already stored locally are highlighted in detail-page summaries and infoboxes.  
If you have a very large amount of local data and detail pages take 0.5 seconds or even several seconds to load, you can turn it off to reduce load time.

## Other Entries

Seshat is designed as an offline data browser for "anime".  
However, games, music, books, and other items on Bangumi are also "entries", so you can fetch those as well.  
The frontend will attempt to render them.
