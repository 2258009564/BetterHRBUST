import Foundation
import Security

enum KeychainStore {
    private static let service = "com.glassous.betterhrbust.ios"

    static func set(_ value: String, account: String) {
        let data = Data(value.utf8)
        let query: [String: Any] = [
            kSecClass as String: kSecClassGenericPassword,
            kSecAttrService as String: service,
            kSecAttrAccount as String: account
        ]
        SecItemDelete(query as CFDictionary)
        var add = query
        add[kSecValueData as String] = data
        add[kSecAttrAccessible as String] = kSecAttrAccessibleAfterFirstUnlockThisDeviceOnly
        SecItemAdd(add as CFDictionary, nil)
    }

    static func get(_ account: String) -> String? {
        let query: [String: Any] = [
            kSecClass as String: kSecClassGenericPassword,
            kSecAttrService as String: service,
            kSecAttrAccount as String: account,
            kSecReturnData as String: true,
            kSecMatchLimit as String: kSecMatchLimitOne
        ]
        var item: CFTypeRef?
        let status = SecItemCopyMatching(query as CFDictionary, &item)
        guard status == errSecSuccess, let data = item as? Data else { return nil }
        return String(data: data, encoding: .utf8)
    }

    static func delete(_ account: String) {
        let query: [String: Any] = [
            kSecClass as String: kSecClassGenericPassword,
            kSecAttrService as String: service,
            kSecAttrAccount as String: account
        ]
        SecItemDelete(query as CFDictionary)
    }
}

enum PreferenceStore {
    static let defaults = UserDefaults.standard

    static func string(_ key: String) -> String { defaults.string(forKey: key) ?? "" }
    static func set(_ value: String?, key: String) { defaults.set(value, forKey: key) }
    static func bool(_ key: String, default defaultValue: Bool = false) -> Bool {
        defaults.object(forKey: key) == nil ? defaultValue : defaults.bool(forKey: key)
    }
    static func set(_ value: Bool, key: String) { defaults.set(value, forKey: key) }
    static func int(_ key: String, default defaultValue: Int = 0) -> Int {
        defaults.object(forKey: key) == nil ? defaultValue : defaults.integer(forKey: key)
    }
    static func set(_ value: Int, key: String) { defaults.set(value, forKey: key) }
}

enum CacheStore {
    private static var folder: URL {
        let url = FileManager.default.urls(for: .applicationSupportDirectory, in: .userDomainMask)[0].appendingPathComponent("BetterHRBUST", isDirectory: true)
        try? FileManager.default.createDirectory(at: url, withIntermediateDirectories: true)
        return url
    }

    static func save<T: Encodable>(_ value: T, name: String) {
        let url = folder.appendingPathComponent(name)
        if let data = try? JSONEncoder().encode(value) {
            try? data.write(to: url, options: .atomic)
        }
    }

    static func load<T: Decodable>(_ type: T.Type, name: String) -> T? {
        let url = folder.appendingPathComponent(name)
        guard let data = try? Data(contentsOf: url) else { return nil }
        return try? JSONDecoder().decode(type, from: data)
    }

    static func loadAcademicAccount(_ owner: AcademicCacheOwner) -> AcademicAccountCache? {
        guard let cache = load(AcademicAccountCache.self, name: owner.fileName), cache.belongs(to: owner) else { return nil }
        return cache
    }

    static func saveAcademicAccount(_ cache: AcademicAccountCache) throws {
        guard cache.belongs(to: cache.owner) else { throw CocoaError(.fileWriteUnknown) }
        try JSONEncoder().encode(cache).write(to: folder.appendingPathComponent(cache.owner.fileName), options: .atomic)
    }

    // A corrupt or unreadable archive must never be treated as an empty new archive.
    static func loadTimetableArchive() throws -> TimetableOverrideArchive? {
        let url = folder.appendingPathComponent("timetable-overrides-v1.json")
        guard FileManager.default.fileExists(atPath: url.path) else { return nil }
        return try JSONDecoder().decode(TimetableOverrideArchive.self, from: Data(contentsOf: url))
    }

    static func saveTimetableArchive(_ archive: TimetableOverrideArchive) throws {
        let url = folder.appendingPathComponent("timetable-overrides-v1.json")
        try JSONEncoder().encode(archive).write(to: url, options: .atomic)
    }

    @discardableResult
    static func clearAcademic() -> Bool {
        let names = ["timetable.json", "timetable-base-v1.json", "scores.json", "exams.json", "exam-history.json", "academic-account-v1.json", "academic-demo-v1.json", "profile.json", "courses.json", "curriculum.json", "notices.json", "overrides.json", "official-schedule-journal-v1.json"]
        var success = true
        for name in names {
            let url = folder.appendingPathComponent(name)
            do { try FileManager.default.removeItem(at: url) }
            catch let error as CocoaError where error.code == .fileNoSuchFile {}
            catch { success = false }
        }
        return success
    }
    static func clearGradeForecastSources() {
        let candidates = (try? FileManager.default.contentsOfDirectory(at: folder, includingPropertiesForKeys: nil)) ?? []
        for url in candidates where url.lastPathComponent.hasPrefix("grade-forecast-source-") && url.pathExtension == "json" {
            try? FileManager.default.removeItem(at: url)
        }
    }

}
