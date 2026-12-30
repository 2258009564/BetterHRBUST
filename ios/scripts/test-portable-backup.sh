#!/usr/bin/env bash
set -euo pipefail
root="$(cd "$(dirname "$0")/../.." && pwd)"
temp="$(mktemp -d)"
trap 'rm -rf "$temp"' EXIT
swiftc "$root/ios/BetterHRBUST/Core/PortableBackup.swift" "$root/ios/scripts/PortableBackupParity.swift" -o "$temp/portable"
"$temp/portable" "$root/shared/testdata/portable-backup.json"
swiftc "$root/ios/BetterHRBUST/Core/PortableBackup.swift" "$root/ios/BetterHRBUST/Core/PortableCourseMapping.swift" \
  "$root/ios/BetterHRBUST/Core/TimetableLogic.swift" "$root/ios/BetterHRBUST/Core/Models.swift" \
  "$root/ios/BetterHRBUST/Core/GpaCalculator.swift" "$root/ios/scripts/PortableCourseMappingParity.swift" -o "$temp/mapping"
"$temp/mapping"
