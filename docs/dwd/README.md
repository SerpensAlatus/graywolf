# Graywolf DWD Weather Alerts

Automated weather warnings for amateur radio APRS networks.

**Release:** v0.1.0-beta.1
**Development version:** V6.2
**Maintainer:** DG2GSV, Germany
**Status:** Public Beta

## Overview

Graywolf DWD extends the Graywolf APRS stack with
automated weather alerts provided by Deutscher
Wetterdienst (DWD).

Official regional weather warnings can be displayed
in the Graywolf web interface and distributed as
APRS objects over amateur radio.

## Features

- Automatic DWD weather warning retrieval
- Configurable German warning regions
- Configurable minimum RF warning level
- APRS weather warning objects
- Stable spatial clustering
- Collision-aware object positioning
- Automatic ALL CLEAR announcements
- APRS object lifecycle management
- Persistent SQLite warning archive
- Warning revision history
- APRS transmission logging
- Interactive statistics
- Date, event and severity filters
- CSV export
- Graywolf dashboard integration
- Theme-aware web interface
- Legacy JSON history migration

## APRS Symbols

| Symbol | Meaning |
| ------ | ------- |
| \! | Active weather warning |
| \0 | ALL CLEAR |

ALL CLEAR is an application-specific convention
indicating that an individual warning has ended
or has been removed from the DWD feed.

It does not mean that all hazards in the region
have disappeared.

## Spatial Clustering

Weather warnings are positioned near the
representative center of the selected region.

The clustering algorithm separates simultaneous
warning objects and preserves allocated positions
where possible.

The target minimum distance is one kilometer.

These coordinates are display positions only.
They do not represent exact hazard locations.

Refer to the official DWD warning area.

## Weather Warning Archive

The extension uses Graywolf's existing SQLite
configuration database.

Additional database tables:

- dwd_alert_archive
- dwd_alert_revisions
- dwd_tx_log

The archive stores observed warnings independently
of the configured RF minimum warning level.

Historical warnings remain available after
their APRS objects have been removed.

## RF Safety

RF transmission requires explicit operator approval
through configuration and environment variables.

Default safeguards include:

- RF disabled by default
- Separate RF arming requirement
- Configurable transmission channel
- Configurable APRS digipeater path
- Minimum regular repeat interval of 30 minutes
- Maximum of two planned transmissions per cycle
- Failed fetches must not trigger withdrawals

Changed warnings and withdrawals may be transmitted
before the regular repeat interval.

The station operator remains responsible for
frequency usage, licensing and local regulations.

A dispatched transmission is not proof of
successful over-the-air reception.

## Web Interface

The extension provides:

- Dashboard weather warnings
- DWD configuration
- DWD Weather History
- Warning details and revisions
- Statistical overview
- APRS transmission log
- CSV export

History route:

    /#/dwd-history

Configuration route:

    /#/preferences/dwd

## Tested Environment

- Raspberry Pi, ARM64
- Linux
- Graywolf APRS stack
- External KISS TNC
- VHF APRS
- SQLite
- Go and Svelte 5

Other platforms and radio configurations have
not yet been verified.

## Weather Data

Weather information is provided by
Deutscher Wetterdienst (DWD).

https://www.dwd.de/

Always consult official weather warnings.

This project is not affiliated with or endorsed
by Deutscher Wetterdienst.

## Disclaimer

This software is experimental.

It is not a certified emergency warning system
and must not be used as the sole source of
safety-critical weather information.

## Credits

Graywolf was originally developed by
Chris Snell, NW5W.

Original project:
https://github.com/chrissnell/graywolf

DWD extension:
DG2GSV, Germany.

## License

This derivative work retains the upstream
Graywolf GPL-2.0 license.

See the LICENSE file in the repository.

## Development and security status

This is an experimental development version.

The isolated build and DWD unit tests passed.
A comprehensive security audit is pending.

Keep RF disabled during initial evaluation.
Restrict web interface access to trusted users.

See [Data Sources](DATA-SOURCES.md).
