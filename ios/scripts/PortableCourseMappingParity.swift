import Foundation
@main struct PortableCourseMappingParity {
 static func main() throws {
  let existing=CustomCourseEntry(id:"existing",courseName:"课程🙂",location:"西A310",teacher:"张老师",day:1,sectionIndex:2,weeks:"第1-5周(单)",category:"lab",note:"备注\n保留",startTime:"",endTime:"")
  let rows=try PortableBackup.courseRows([existing],teachingWeeks:19)
  precondition(rows.map(\.week)==[1,3,5])
  precondition(rows.allSatisfy{$0.start=="10:10" && $0.end=="11:50"})
  let custom=PortableBackup.Course(name:"自定课",category:"custom",week:3,day:2,start:"09:05",end:"09:50",location:"A",teacher:"",note:" 原样保留 ")
  let entry=PortableBackup.makeEntry(custom)
  precondition(entry.weeks=="第3周" && entry.sectionIndex==1)
  let roundtrip=try PortableBackup.courseRows([entry],teachingWeeks:19)
  precondition(roundtrip==[custom])
  var invalid=existing;invalid.weeks="无法解释"
  precondition((try? PortableBackup.courseRows([invalid],teachingWeeks:19))==nil)
  print("iOS real custom-course model and timetable mapping: repeat weeks, slot clocks, exact custom time, text, invalid weeks passed")
 }
}
