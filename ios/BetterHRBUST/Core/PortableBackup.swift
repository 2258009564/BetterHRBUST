import Foundation

/// Portable values only. Private account IDs and persistent storage keys never enter this type.
enum PortableBackup {
    static let format = "BetterHRBUST-portable-backup"
    static let maxBytes = 512 * 1024
    static let maxCourses = 512
    struct Course: Codable, Hashable {
        let name: String
        let category: String
        let week: Int
        let day: Int
        let start: String
        let end: String
        let location: String
        let teacher: String
        let note: String
        var valid: Bool {
            PortableBackup.text(name, limit: 256) && !name.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty &&
                ["custom", "lab"].contains(category) && (1...26).contains(week) && (1...7).contains(day) &&
                PortableBackup.clock(start) && PortableBackup.clock(end) && start < end &&
                PortableBackup.text(location, limit: 512) && PortableBackup.text(teacher, limit: 512) &&
                PortableBackup.text(note, limit: 4096, multiline: true)
        }
    }

    struct File: Codable {
        var format: String = PortableBackup.format
        var version: Int = 1
        var semester: String?
        var courses: [Course]?
        var appearance: String?
    }

    struct Plan {
        let added: [Course]
        let duplicates: Int
    }

    enum Invalid: LocalizedError {
        case unsupported, missing, course, appearance, size, term
        var errorDescription: String? {
            switch self {
            case .unsupported: return "文件类型或版本不支持"
            case .missing: return "缺少备份内容"
            case .course: return "学期或课程记录无效"
            case .appearance: return "外观模式不支持"
            case .size: return "备份文件太大或编码有误"
            case .term: return "备份学期与当前已确认学期不同"
            }
        }
    }

    private static func text(_ s: String, limit: Int, multiline: Bool = false) -> Bool {
        s.utf8.count <= limit && !s.unicodeScalars.contains { scalar in
            let v = scalar.value
            return v == 0xFFFD || v == 127 || (v < 32 && !(multiline && [9,10,13].contains(v)))
        }
    }
    private static func clock(_ s: String) -> Bool {
        s.range(of: #"^(?:[01][0-9]|2[0-3]):[0-5][0-9]$"#, options: .regularExpression) != nil && s.utf8.count == 5
    }
    static func validate(_ f: File) throws -> File {
        guard f.format == format, f.version == 1 else { throw Invalid.unsupported }
        guard (f.semester == nil) == (f.courses == nil), f.courses != nil || f.appearance != nil else { throw Invalid.missing }
        if let courses = f.courses {
            guard let term = f.semester, term.utf8.count == 6,
                  term.range(of: #"^[0-9]{4}-[12]$"#, options: .regularExpression) != nil,
                  courses.count <= maxCourses, courses.allSatisfy(\.valid) else { throw Invalid.course }
        }
        if let appearance = f.appearance, !["system", "light", "dark"].contains(appearance) { throw Invalid.appearance }
        return f
    }
    static func encode(_ f: File) throws -> Data {
        let encoder = JSONEncoder()
        encoder.outputFormatting = [.prettyPrinted, .sortedKeys, .withoutEscapingSlashes]
        let data = try encoder.encode(validate(f))
        guard data.count <= maxBytes else { throw Invalid.size }
        return data
    }
    private static func rejectRepeatedKeys(_ data: Data) throws {
        let bytes = Array(data)
        var stack: [Set<String>?] = []
        var i = 0
        while i < bytes.count {
            switch bytes[i] {
            case 123, 91: // { [
                guard stack.count < 8 else { throw Invalid.unsupported }
                stack.append(bytes[i] == 123 ? Set<String>() : nil)
            case 125, 93: // } ]
                stack.removeLast()
            case 34: // "
                let start = i
                i += 1
                while i < bytes.count && bytes[i] != 34 {
                    if bytes[i] == 92 { i += 1 }
                    i += 1
                }
                var next = i + 1
                while next < bytes.count && [9,10,13,32].contains(bytes[next]) { next += 1 }
                if next < bytes.count && bytes[next] == 58 {
                    let key = try JSONDecoder().decode(String.self, from: Data(bytes[start...i]))
                    guard !stack.isEmpty, var keys = stack.last ?? nil, keys.insert(key).inserted else { throw Invalid.unsupported }
                    stack[stack.count-1] = keys
                }
            default: break
            }
            i += 1
        }
    }
    static func decode(_ data: Data) throws -> File {
        guard data.count <= maxBytes, let _ = String(data: data, encoding: .utf8) else { throw Invalid.size }
        guard let object = try JSONSerialization.jsonObject(with: data) as? [String: Any],
              Set(object.keys).isSubset(of: ["format","version","semester","courses","appearance"]),
              object["format"] != nil, object["version"] != nil,
              !object.values.contains(where: {$0 is NSNull}) else { throw Invalid.unsupported }
        if let contents = object["courses"] {
            guard let courses = contents as? [[String:Any]], courses.count <= maxCourses else { throw Invalid.course }
            let fields: Set<String> = ["name","category","week","day","start","end","location","teacher","note"]
            guard courses.allSatisfy({Set($0.keys) == fields && !$0.values.contains(where: {$0 is NSNull})}) else {throw Invalid.course}
        }
        try rejectRepeatedKeys(data)
        return try validate(JSONDecoder().decode(File.self, from: data))
    }
    static func plan(_ f: File, currentTerm: String, current: [Course]) throws -> Plan {
        _ = try validate(f)
        guard let courses = f.courses else { return Plan(added: [], duplicates: 0) }
        guard !currentTerm.isEmpty, currentTerm == f.semester else { throw Invalid.term }
        var seen = Set(current)
        let added = courses.filter { seen.insert($0).inserted }
        return Plan(added: added, duplicates: courses.count - added.count)
    }
}
