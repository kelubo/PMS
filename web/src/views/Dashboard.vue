<template>
  <div class="page">
    <h2>概览</h2>
    <div class="dashboard-grid">
      <el-card class="stat-card" @click="$router.push('/projects')">
        <div class="hint">项目总数</div>
        <div class="stat-value">{{ counts.total || 0 }}</div>
      </el-card>
      <el-card v-for="item in counts.statuses || []" :key="item.status" class="stat-card" @click="$router.push({ path: '/projects', query: { project_status: item.status } })">
        <div class="hint">{{ item.status || '未填状态' }}</div>
        <div class="stat-value">{{ item.count }}</div>
      </el-card>
    </div>

    <el-card class="table-wrap" style="margin-top: 16px">
      <p>
        服务状态：
        <el-tag :type="health === 'ok' ? 'success' : 'danger'">{{ health }}</el-tag>
      </p>
      <p class="hint">
        PMS 从 CMDB 的 projects 表拆出，项目档案以这里为准。原 CMDB 项目页面待 PMS 稳定运行后清列收尾；
        运行时两个系统不互连数据库，需要展示对方数据走 API。
      </p>
      <el-button type="primary" plain @click="$router.push('/projects')">查看项目档案</el-button>
    </el-card>
  </div>
</template>

<script>
import { api, msg } from '../api'

export default {
  name: 'Dashboard',
  data() {
    return { health: '检查中', counts: {} }
  },
  async mounted() {
    try {
      const [health, counts] = await Promise.all([api.health(), api.dashboard()])
      this.health = health.status || 'ok'
      this.counts = counts || {}
    } catch (e) {
      this.$message.error(msg(e))
      this.health = '异常'
    }
  }
}
</script>
