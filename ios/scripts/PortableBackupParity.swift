import Foundation

@main struct PortableBackupParity {
    struct Vector: Decodable { let name:String; let raw:String; let ok:Bool }
    struct Fixture: Decodable {
        let cases:[Vector];let existing:[PortableBackup.Course];let add:[PortableBackup.Course];let currentTerm:String;let duplicates:Int
    }
    static func main() throws {
        let fixture=try JSONDecoder().decode(Fixture.self,from:Data(contentsOf: URL(fileURLWithPath:CommandLine.arguments[1])))
        for c in fixture.cases {
            let result=try? PortableBackup.decode(Data(c.raw.utf8))
            guard (result != nil)==c.ok else {fatalError(c.name)}
            if let file=result{
                let roundtrip=try PortableBackup.decode(PortableBackup.encode(file))
                precondition(roundtrip.format==file.format && roundtrip.version==file.version && roundtrip.courses==file.courses &&
                    roundtrip.semester==file.semester && roundtrip.appearance==file.appearance,c.name)
                if c.name=="complete"{
                    let plan=try PortableBackup.plan(file,currentTerm:fixture.currentTerm,current:fixture.existing)
                    precondition(plan.added==fixture.add && plan.duplicates==fixture.duplicates)
                    precondition((try? PortableBackup.plan(file,currentTerm:"2027-1",current:[]))==nil)
                    let reimport=try PortableBackup.plan(file,currentTerm:fixture.currentTerm,current:fixture.existing+fixture.add)
                    precondition(reimport.added.isEmpty)
                }
            }
        }
        precondition((try? PortableBackup.decode(Data(repeating:32,count:PortableBackup.maxBytes+1)))==nil)
        print("\(fixture.cases.count) shared backup cases + roundtrip, merge/reimport, term and size checks passed")
    }
}
