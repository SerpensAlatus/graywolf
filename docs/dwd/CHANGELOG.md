# Changelog

## v0.1.0-beta.1

Initial public beta candidate.

### Added

- DWD regional weather warning integration
- APRS warning object generation
- Automatic object lifecycle management
- ALL CLEAR announcements
- Spatial warning object clustering
- Persistent SQLite archive
- Warning revision tracking
- Transmission logging
- Legacy history migration
- History REST API
- Web history interface
- Statistical charts
- CSV export
- Dashboard history shortcut

### Changed

- Improved dashboard weather icons
- Corrected RF arming status display
- Unified active APRS warning symbol
- Replaced ALL CLEAR question mark with circle

### Known Limitations

- ARM64 Linux is the primary tested platform.
- Legacy cleared objects can retain overlapping
  coordinates until their lifecycle ends.
- Display coordinates are not hazard coordinates.
- Warning identity depends on region, event
  and warning start time.
- Changes to warning start time may create
  a new archive entry.
- Some existing upstream web API tests fail;
  their relationship to the extension remains
  to be investigated.
- Additional integration and security review
  is required before a stable release.
