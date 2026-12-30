@main struct AcademicAccountCacheAppParity {
    @MainActor static func main() async throws {
        let root = URL(fileURLWithPath: CommandLine.arguments[1], isDirectory: true)
        CacheStore.folder = root
        try FileManager.default.createDirectory(at: root, withIntermediateDirectories:true)
        let calendar = try JSONDecoder().decode(SchoolCalendarFile.self,
            from:Data(contentsOf:URL(fileURLWithPath:CommandLine.arguments[2])))
        let formatter = ISO8601DateFormatter()
        let now = formatter.date(from:"2026-12-30T04:00:00Z")!
        let scoreA=ScoreItem(year:"2026",term:"2",courseId:"A",courseName:"A private grade",score:"98",credit:3,property:"必修",passed:true)
        let examA=ExamItem(courseId:"A",courseName:"A private exam",time:"2027-01-05 08:10",location:"A310",property:"正常考试")
        let courseA=CurrentCourseItem(courseId:"A",courseSeq:"1",courseName:"A private course",teacher:"甲",credit:3,property:"必修",examWay:"考试",examType:"正常考试",timeAndPlace:"A310")
        let noticeA=NoticeItem(id:"a",title:"A notice",content:"A",date:"2026-12-30")
        let ownerA=AcademicCacheOwner.make(realm:"official",account:"sample-a",studentId:"101")!
        let cacheA=AcademicAccountCache(owner:ownerA,profile:PersonalInfo(studentNumber:"sample-a",realName:"A"),timetable:TimetableResult(),
            baseTimetable:TimetableResult(),scores:[scoreA],exams:[examA],examHistoryComplete:true,courses:[courseA],
            curriculum:CurriculumPlanResult(groups:[],totalRequiredCredits:123),notices:[noticeA],year:"46",term:"2",courseTerm:"2026-2",lastSyncAt:now)
        func app(_ account:String="sample-a",_ id:String="101")->FixtureAppState{
            let value=FixtureAppState(now:now,calendar:calendar)
            value.username=account;value.studentId=id
            return value
        }
        var assertions=0, failures=0
        func check(_ condition:Bool,_ message:String) {
            assertions += 1
            if !condition { failures += 1; print("failure: \(message)") }
        }
        func privateDataEmpty(_ a:FixtureAppState)->Bool {
            a.scores.isEmpty && a.exams.isEmpty && a.courses.isEmpty &&
                a.curriculum.totalRequiredCredits==nil && a.notices.isEmpty
        }
        CacheStore.save(cacheA.profile,name:"profile.json")
        CacheStore.save(cacheA.scores,name:"scores.json")
        CacheStore.save(cacheA.exams,name:"exams.json")
        CacheStore.save(cacheA.courses,name:"courses.json")
        CacheStore.save(cacheA.curriculum,name:"curriculum.json")
        CacheStore.save(cacheA.notices,name:"notices.json")
        let legacyB=app("sample-b","102");legacyB.restoreCache()
        check(privateDataEmpty(legacyB),"legacy A sections cannot appear on B cold startup")
        check(legacyB.profile.studentNumber.isEmpty,"legacy A profile cannot appear on B cold startup")
        #if BASELINE
        print("baseline account isolation: \(assertions) assertions, \(failures) failures")
        if failures > 0 { exit(1) }
        #else
        CacheStore.save(cacheA,name:ownerA.fileName)
        let original=try Data(contentsOf:root.appendingPathComponent(ownerA.fileName))
        let b=app("sample-b","102");b.restoreCache()
        check(privateDataEmpty(b) && b.profile.studentNumber.isEmpty,"owner mismatch hides all A sections")
        let otherId=app("sample-a","different");otherId.restoreCache()
        check(privateDataEmpty(otherId),"same username but different internal ID cannot consume cache")
        let custom=app();custom.connectionMode = .custom;custom.restoreCache()
        check(privateDataEmpty(custom),"same username but different deployment cannot consume cache")
        let signedOut=app();signedOut.isLoggedIn=false;signedOut.restoreCache()
        check(privateDataEmpty(signedOut),"logged out startup cannot hydrate private data")
        check(try Data(contentsOf:root.appendingPathComponent(ownerA.fileName))==original,"mismatched projections did not overwrite A snapshot")
        let a=app();a.restoreCache()
        check(a.scores == [scoreA] && a.exams == [examA] && a.examHistoryComplete && a.courses == [courseA],"A restores its own offline score, exam, and course")
        check(a.profile.realName=="A" && a.notices == [noticeA] && a.curriculum.totalRequiredCredits==123 && a.lastSyncAt==now,"A restores its own profile, plan and date")
        a.applyConnectionMode(.atrust)
        check(a.scores == [scoreA] && a.exams == [examA],"official direct/aTrust share one data identity")
        a.customBaseUrl="https://different.fixture.invalid/academic/"
        _=a.applyCustomBaseUrl()
        check(privateDataEmpty(a) && a.studentId.isEmpty,"changing to a different deployment clears private projection and old internal ID")
        a.applyConnectionMode(.direct)
        let loginA=await a.login(username:"sample-a",password:"fixture",captcha:"1234")
        check(loginA==nil && a.scores == [scoreA] && a.exams == [examA],"same owner reauth with partial score/exam fetch preserves its known data")
        check(!a.examHistoryComplete,"failed page refresh retained records but marks incomplete")
        await a.logout()
        check(privateDataEmpty(a) && a.profile.studentNumber.isEmpty,"logout clears memory immediately")
        check(CacheStore.load(AcademicAccountCache.self,name:ownerA.fileName)?.owner==ownerA,"logout preserves own verified snapshot for offline reauthentication")
        let loginB=await a.login(username:"sample-b",password:"fixture",captcha:"1234")
        check(loginB==nil && privateDataEmpty(a) && a.profile.studentNumber=="sample-b","B login with several failed data sections cannot inherit A")
        let ownerB=AcademicCacheOwner.make(realm:"official",account:"sample-b",studentId:"102")!
        let savedB=CacheStore.load(AcademicAccountCache.self,name:ownerB.fileName)
        check(savedB?.owner==ownerB && savedB?.scores.isEmpty==true && savedB?.exams.isEmpty==true && savedB?.courses.isEmpty==true,"B partial snapshot contains no A data")
        // Term changes on the same account are independent of account-level historic grades.
        let spring=app();spring.fixtureNow=formatter.date(from:"2027-03-01T04:00:00Z")!;CacheStore.save(cacheA,name:ownerA.fileName);spring.restoreCache()
        check(spring.scores==[scoreA] && spring.courses.isEmpty,"cold startup on next term keeps historic grades but hides previous-term current courses")
        // Stale actual score response after logout/another login must not publish or persist A.
        let racing=app();racing.restoreCache()
        racing.http.holdNextScores=true
        let old=Task { @MainActor in await racing.syncAll(manual:true) }
        while racing.http.waitingScore==nil { await Task.yield() }
        await racing.logout()
        let second=await racing.login(username:"sample-b",password:"fixture",captcha:"1234")
        check(second==nil && racing.profile.studentNumber=="sample-b","B can log in while A request suspended")
        racing.http.releaseScores();await old.value
        check(racing.scores.isEmpty && CacheStore.load(AcademicAccountCache.self,name:ownerB.fileName)?.scores.isEmpty==true,"late A grade did not publish or overwrite B")
        racing.http.holdNextEvaluation = true
        let oldEvaluation = Task { @MainActor in await racing.loadEvaluations() }
        while racing.http.waitingEvaluation == nil { await Task.yield() }
        await racing.logout()
        _ = await racing.login(username:"sample-a",password:"fixture",captcha:"1234")
        racing.http.releaseEvaluation(); await oldEvaluation.value
        check(racing.evaluations.isEmpty,"late previous account evaluation did not publish")
        let clearingOwner=AcademicCacheOwner.make(realm:"official",account:"sample-a",studentId:"101")!
        racing.clearAcademicAccountCache()
        check(privateDataEmpty(racing) && CacheStore.load(AcademicAccountCache.self,name:clearingOwner.fileName)==nil,"clear offline cache clears persisted and displayed account data")
        check(CacheStore.load(TimetableOverrideArchive.self,name:"timetable-overrides-v1.json") != nil,"clear academic cache preserves manual timetable archive")
        print("actual AppState+CacheStore account isolation checks=\(assertions) failures=\(failures)")
        if failures>0 {exit(1)}
        #endif
    }
}
