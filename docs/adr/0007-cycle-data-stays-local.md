# Cycle data stays local and never reaches Telegram

The Cycle (phase D) is the most private data an Instance holds. It is off until the Owner turns on «Учитывать цикл»; the Owner then enters period start dates by hand, and the Instance predicts the next periods from them itself. No Cycle data leaves the Instance: the Bot never shows Cycle data or the Tags the Cycle gives to dates, and when the Cycle causes Conflicts, the Bot says only «В плане есть конфликты». The data is kept in the database like every other record, so backups contain it, and it is not encrypted at rest. There is no live link to external tracker apps: no known tracker app offers an ICS feed, and HealthKit and Health Connect keep their data on the phone, where the Instance cannot reach it.

## Considered Options

- An ICS or URL subscription to an external tracker app: rejected because no known tracker app offers such a feed, and HealthKit and Health Connect give their data only to apps on the device. A CSV import of Cycle data stays in P-1 Later.
- App-level encryption of Cycle data: rejected. The Instance builds the morning Plan draft without the Owner, so it must read the data unattended. A key it can read sits on the same disk and protects nothing; a key the Owner keeps elsewhere means key management for one Owner on a LAN and a way to lose the data.
- A separate database file for Cycle data: rejected because it adds a second file to migrate, back up and restore, and protects nothing while it sits in the same data directory and the same backups. Keeping it out of backups would make a restore lose it.

## Consequences

- README says that backups, automatic copies and full archives alike, contain Cycle data, and recommends HTTPS (a reverse proxy, ADR 0005) or a VPN.
- «Удалить все данные цикла» (with a confirm) deletes the data and runs VACUUM, so freed pages do not keep it in the database file. Older backups still hold it: automatic copies until they rotate out, up to 7 days; `pre-migrate-*` copies and downloaded full archives until they are deleted.
- `microjira seed` writes no Cycle data.
