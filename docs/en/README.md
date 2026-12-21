# Seshat

> This document is machine-translated from the Chinese original. [中文](../../README.md)

An offline-first anime data management and browsing tool. All data is stored locally.  
Special thanks to [Bangumi](https://bgm.tv/) for the data source.

<img src="../image/readme-02.png" width="600"/>
<div style="display:flex">
<img src="../image/readme-01.png" width="300"/><img src="../image/readme-03.png" width="300"/>
</div>

## Main Features

- Bidirectional linking and multi-dimensional search
- Offline-first: data is stored locally and the network is only used when fetching
- ELO rating and ranking
- Synchronize your Bangumi data
- Character and person photo albums

The frontend and backend are separated. The API design used by Seshat to obtain data is fully compatible with the Bangumi API.
Therefore, you can also use the Seshat frontend directly to access Bangumi content.  
When local data is insufficient, it automatically falls back to fetching data remotely.

## Usage

For first-time use, please read the [Quick Guide](guide.md).  
For detailed functionality, see [Browsing and Rating](usage.md), [Managing Data](manage.md), and [Configuration](config.md).

To upgrade from 1.x, please read the [Migration Guide](MIGRATION.md).

Seshat is available as both Desktop and Server editions.  
Both have identical functionality and behavior. The Desktop edition runs as a desktop application, while the Server edition serves the frontend through a browser.

### Seshat Desktop

Download the installer for your platform and run it after installation.

On macOS, when opening the application you may see a prompt saying "cannot be opened because it cannot be verified...". This is because I cannot afford the $99/year Apple certificate.  
After installation, open Terminal, type `xattr -cr `, drag the Seshat application into the Terminal window, and press Enter.

On Windows, the first time you open the installer or Server program, a blue Defender window may appear. This is also because I cannot afford a Microsoft certificate...  
Just click "More info" and then "Run anyway".

For Linux, please use Server~~, because I was too lazy QvQ, sorry.~~

### Seshat Server

On macOS and Linux, run `chmod +x` before starting it, then run `./seshat-server-xxx`.  
On Windows, just double-click to run it.

Keep the terminal window open while it is running. After startup, the browser opens automatically.  
If the browser does not open automatically, visit `http://127.0.0.1:12500` (or the address and port in your configuration).

## Contributing and License

Thank you for being willing to contribute data to Seshat. Please read the [Contributing Guide](CONTRIBUTING.md).  
The contents of this repository are licensed under the [GNU Affero General Public License v3.0](../../LICENSE) (AGPL-3.0-only). Contributions submitted to Seshat are released under the same license by default.  

Copyright (C) 2026 Vanadiry
