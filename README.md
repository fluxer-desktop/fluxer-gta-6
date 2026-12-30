# Fluxer Desktop 

**fluxer-gta-6** (`v1.4.0`) provides a clean **Go** manifest indexer and SHA-256 release verifier for **Fluxer (`fluxer.app` / `fluxer.gg`)** GTA VI community hubs — organizing runner announcements, mod channels, and build checksums for LARP, VODKA, VISE, and Suspect.

<img width="617" height="324" alt="image" src="https://github.com/user-attachments/assets/9af16490-0f73-4e7c-9b22-3cabbbf7ea68" />
<img width="576" height="347" alt="image" src="https://github.com/user-attachments/assets/e20a0e86-6137-4ad5-9317-1381a1058c23" />

## Hub Channel Indexing & Checksum Audits

- **Structured Channel Registry**: Maps official community release channels, patch-note feeds, and troubleshooting threads into a clean JSON digest.
- **SHA-256 Integrity Validation**: Verifies downloaded launcher and mod archives locally against published hub digests before extraction.
- **Zero-Dependency Go Binary**: Single static CLI tool with strict read-only local verification.

<img width="556" height="440" alt="image" src="https://github.com/user-attachments/assets/62b9160a-3fd0-4858-b4ce-35d963a3bed5" />

## Go Hub Indexer Build

```bash
go build -o fluxer-digest.exe ./cmd/fluxer-digest
./fluxer-digest.exe -hub leonida -channel releases
```

<img width="1080" height="607" alt="image" src="https://github.com/user-attachments/assets/93fd9950-5807-40bc-b5f3-b6e418e4b6ff" />
