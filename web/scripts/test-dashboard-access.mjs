import assert from 'node:assert/strict'
import { Permission, permissionDefinitions } from '../src/generated/permissions.ts'
import { canAccessDashboard, canAccessDashboardPath, canOpenDashboardPage, dashboardPages } from '../lib/dashboard-menu.ts'
assert.deepEqual(Object.values(Permission), permissionDefinitions.map(p => p.Code))
const grader = {permissions: [Permission.ExamGrade]}
assert.equal(canAccessDashboardPath(grader, '/dashboard/exams/records'), true)
assert.equal(canAccessDashboardPath(grader, '/dashboard/exams/list'), false)
assert.equal(canAccessDashboardPath({permissions: [Permission.UserView]}, '/dashboard/settings/departments'), true)
assert.equal(canAccessDashboardPath({permissions: [Permission.UserView]}, '/dashboard/settings/permissions'), false)
for (const user of [{}, { permissions: [] }, { permissions: ['unrelated:permission'] }]) {
  assert.equal(canAccessDashboard(user), false)
  for (const path of ['/dashboard', '/dashboard/profile', ...dashboardPages.map(p => p.href)]) assert.equal(canAccessDashboardPath(user, path), false)
}
for (const permission of new Set(dashboardPages.flatMap(p => p.permissions))) {
  const user = { permissions: [permission] }
  assert.equal(canAccessDashboard(user), true)
  assert.equal(canAccessDashboardPath(user, '/dashboard'), true)
  assert.equal(canAccessDashboardPath(user, '/dashboard/profile'), true)
  for (const page of dashboardPages) assert.equal(canAccessDashboardPath(user, page.href), canOpenDashboardPage(user, page))
}
assert.equal(canAccessDashboardPath({permissions: [Permission.TrainingContent]}, '/dashboard/exams/papers/123/edit'), true)
assert.equal(canAccessDashboardPath({permissions: [Permission.CourseManage]}, '/dashboard/exams/papers/123/edit'), false)
assert.equal(canAccessDashboardPath({permissions: [Permission.TrainingContent]}, '/dashboard/exams/papers-other'), false)
assert.equal(canAccessDashboardPath({permissions: [Permission.TrainingContent]}, '/dashboard/exams/paper-imports'), true)
assert.equal(canAccessDashboardPath({permissions: [Permission.CourseManage]}, '/dashboard/exams/paper-imports'), false)
for (const page of dashboardPages) assert.equal(canAccessDashboardPath({isOrgAdmin: true}, page.href), true)
assert.equal(canAccessDashboard({isOrgAdmin: true}), true)
assert.equal(canAccessDashboardPath({isOrgAdmin: true}, '/dashboard/unknown'), false)
console.log('Dashboard access: admin, individual permissions, denied users, direct routes and edit routes passed.')
