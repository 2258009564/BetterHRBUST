# 课程名录四个 PR 的合并结果

使用 #111 的数据边界和同一课程身份作为起点，组合 #154 的考核、考试，#137 的课程资料入口和 #140 的附件搜索。四项仍是独立 PR。在一次性验证分支上测试，不要改写任一 PR。

本次核验的基线：#111 064e2055168d906639c029159536ddc8b6266e80，#154 3bed2541ad2c5b014a4c47a5a3d82607380a76e2，#140 e6c1e7ecb1d37ff6cd5cb9ed2e31d6831985022a；#137 为 68936c83f2a084093d150ac5107810b465474014 上的两个增量，最终 git tree 见下方脚本输出。

#111、#154、#137 同时改了 CoursesScreen.kt；唯一需要手工选择的是 Android 的课程卡。目录保留 #111 的真实课程号、并列教学班、选课信息和历史重修；在这张卡的同一份详情内显示 #154 的下场考试、报分口径，#137 的「课程资料」点开后替换详情弹层，不叠两张弹层。关掉资料回同一门课，再退回原列表。#140 的资料库附件通过目录进入。

用下面的顺序可复现。本目录中的两个补丁仅处理下述基线与本文件。其他文件让 Git 正常合并。若任一 PR 继续改动，先读差异再应用，不要覆盖后来提交。

```sh
# 在一次性 worktree 中，先 fetch 当前四个 PR 为 pr-111 等名称
git switch -c verify-four-courses pr-111
A=android/app/src/main/java/com/glassous/betterhrbust/feature/courses/CoursesScreen.kt
git merge --no-commit --no-ff pr-154
# 此处唯一冲突应当是 $A；取 #111 版本再应用第一份补丁
git show HEAD:"$A" > "$A"
git apply /path/to/integrate-154-after111.patch
git add "$A" && git commit -m "Integrate course identity with assessment and exams"
git merge --no-commit --no-ff pr-137
# 此处唯一冲突同样应当是 $A
git show HEAD:"$A" > "$A"
git apply /path/to/integrate-137-after111-154.patch
git add "$A" && git commit -m "Keep materials in the same course detail"
git merge --no-ff pr-140
# 可直接比对预期的完整 Android 文件
cmp /path/to/CoursesScreen.kt "$A"
```

原生资料提交的 tree: `f778ba39990f4204826288dc164407ebe54305cd`。组合四个 PR 后的 tree: `8f2c88007ae3179b606438cbf55e936f73d69adc`。
