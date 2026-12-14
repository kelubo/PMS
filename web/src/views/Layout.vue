<template>
  <el-container class="layout">
    <el-aside width="200px" class="aside">
      <div class="logo">PMS</div>
      <el-menu :default-active="$route.path" router background-color="#304156" text-color="#bfcbd9" active-text-color="#409eff">
        <el-menu-item index="/dashboard">概览</el-menu-item>
        <el-menu-item index="/projects">项目档案</el-menu-item>
      </el-menu>
    </el-aside>
    <el-container>
      <el-header class="header">
        <span class="title">项目管理系统</span>
        <span class="user">
          {{ username || 'admin' }}
          <el-button type="text" @click="onLogout">退出</el-button>
        </span>
      </el-header>
      <el-main class="main"><router-view /></el-main>
    </el-container>
  </el-container>
</template>

<script>
import { mapGetters } from 'vuex'

export default {
  name: 'Layout',
  computed: {
    ...mapGetters(['username'])
  },
  methods: {
    async onLogout() {
      await this.$store.dispatch('logout')
      this.$router.push('/login')
    }
  }
}
</script>

<style scoped>
.layout,
.main { height: 100%; }
.aside { background: #304156; overflow-y: auto; }
.logo {
  height: 60px;
  line-height: 60px;
  text-align: center;
  color: #fff;
  font-size: 20px;
  font-weight: 500;
  letter-spacing: 1px;
}
.header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  background: #fff;
  border-bottom: 1px solid #e6e8eb;
}
.title { font-weight: 500; }
.user { color: #606266; }
</style>
