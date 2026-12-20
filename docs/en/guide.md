# Quick Guide

> This document is machine-translated from the Chinese original. [中文](../guide.md)

If you are a regular user, please read this guide along with [Browsing and Rating](usage.md) and [Managing Data](manage.md).  
You do not need to modify the configuration file, because a usable and complete configuration is preset.

Advanced users should also read [Configuration](config.md).  
Developers who want to integrate Seshat into other software should also read the [API Design Notes](../api/design.md) and [OpenAPI Documentation](../api/openapi.yaml).

## Starting

After the program starts, visit `http://127.0.0.1:12500/` to open the WebUI. The Desktop edition starts directly.  
On first run, you will see an empty page because no data has been fetched yet.

### Network

If your network cannot directly access Bangumi, you can configure a proxy for the backend.  
Unfortunately, Bangumi is currently blocked by the GFW. If you are in mainland China, you will most likely be unable to access it directly...

If your proxy tool supports TUN mode, enable it and you will not need to configure a separate proxy for Seshat.  
(Depending on the tool, this mode may be called virtual network adapter mode, enhanced mode, take over all traffic, transparent proxy, etc.)

See [Configuration](config.md#proxy) for proxy settings.

## Getting an Anime ID

To fetch data, you first need to know the anime's `ID`. This is the unique ID assigned to each entry by Bangumi, and Seshat uses it to identify anime as well.

You can search for an anime name directly in "Upstream ID Search" on the "Manage Data" page, then click the plus button to the right of the result.

You can also visit [Bangumi](https://bgm.tv/), open an anime detail page, and check the browser address bar.  
Taking *CLANNAD* as an example, `51` in the address bar is the anime's ID.

<div style="display:flex; gap:8px;">
<img src="../image/guide-01.png" width="400"/><img src="../image/guide-02.png" width="400"/>
</div>

## First Data Fetch

Open the "Manage Data" page, keep the source set to "Specify IDs", and enter `51` in the input box.  
Keep the other options at their defaults, then click "Start Fetch" and confirm in the dialog.

The program will fetch:

- Anime details and poster
- Episode list
- Cast, staff list, and their images and details

Fetch progress appears in the bottom-right corner. Depending on your network, this takes from a few seconds to about a minute.  
After fetching succeeds, return to the home page and you will see the anime's poster.

To add more anime, maintain Trackers, or refresh in batches later, see [Managing Data](manage.md).  
To learn about detail pages, search, rating, and statistics, see [Browsing and Rating](usage.md).
