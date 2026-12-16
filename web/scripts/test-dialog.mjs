import assert from "node:assert/strict"
import { dialog, dialogStore } from "../components/dialog/dialog.ts"

for (const content of [null, undefined, "", "   "]) {
  assert.throws(() => dialog.confirm({ title: "删除？", content }), /正文/)
  await assert.rejects(dialog.alert({ content }), /正文/)
}
assert.equal(dialogStore.current(), undefined)

const notice = dialog.alert("请检查网络连接")
const confirmation = dialog.confirm({ content: "放弃本次修改？" })
const first = dialogStore.current()
assert.equal(first.alert, true)
assert.equal(first.options.content, "请检查网络连接")
dialogStore.finish(first, true)
await notice
const second = dialogStore.current()
assert.equal(second.alert, false)
dialogStore.finish(first, false)
assert.equal(dialogStore.current(), second)
dialogStore.finish(second, true)
assert.equal(await confirmation, true)

const active = dialog.confirm({ content: "发布试卷？" })
const waiting = dialog.confirm({ content: "删除课程？" })
dialogStore.cancelAll()
assert.deepEqual(await Promise.all([active, waiting]), [false, false])
assert.equal(dialogStore.current(), undefined)
console.log("消息对话框正文、排队、重复回调和离开页面取消测试通过")
