<template>
  <div class="page">
    <div class="toolbar">
      <h2>项目档案</h2>
      <el-input v-model="filters.q" class="filter-input" clearable placeholder="全字段搜索" @keyup.enter="load(1)" />
      <el-input v-model="filters.projectName" class="filter-input" clearable placeholder="项目名称" @keyup.enter="load(1)" />
      <el-input v-model="filters.responsiblePerson" class="filter-input" clearable placeholder="负责人" @keyup.enter="load(1)" />
      <el-input v-model="filters.projectStatus" class="filter-input" clearable placeholder="项目状态" @keyup.enter="load(1)" />
      <el-button type="primary" @click="load(1)">查询</el-button>
      <el-button @click="resetFilters">重置</el-button>
      <el-button type="success" @click="openCreate">新增项目</el-button>
    </div>

    <el-card class="table-wrap">
      <el-table :data="items" v-loading="loading" size="small" border style="width: 100%">
        <el-table-column prop="id" label="ID" width="60" />
        <el-table-column prop="projectName" label="项目名称" min-width="160" show-overflow-tooltip />
        <el-table-column prop="projectNameEn" label="英文名" min-width="140" show-overflow-tooltip />
        <el-table-column prop="responsiblePerson" label="负责人" width="100" />
        <el-table-column prop="projectStatus" label="状态" width="100">
          <template #default="{ row }">
            <el-tag v-if="row.projectStatus" size="small">{{ row.projectStatus }}</el-tag>
            <span v-else class="hint">—</span>
          </template>
        </el-table-column>
        <el-table-column prop="repositoryUrl" label="版本库" min-width="180" show-overflow-tooltip />
        <el-table-column prop="testEnvironmentIpHost" label="测试宿主机" width="130" />
        <el-table-column prop="productionDomain" label="正式域名" width="150" show-overflow-tooltip />
        <el-table-column label="操作" width="130" fixed="right">
          <template #default="{ row }">
            <el-button type="text" @click="openEdit(row)">编辑</el-button>
            <el-button type="text" class="danger-text" @click="remove(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
      <div style="margin-top: 12px; text-align: right">
        <el-pagination
          background
          layout="total, prev, pager, next"
          :total="total"
          :page-size="size"
          :current-page="page"
          @current-change="load"
        />
      </div>
    </el-card>

    <el-dialog v-model="dialog" :title="editingId ? '编辑项目' : '新增项目'" width="820px" top="4vh">
      <el-form ref="formRef" :model="form" label-width="170px" size="small">
        <div v-for="section in sections" :key="section.title">
          <div class="form-section">{{ section.title }}</div>
          <el-row :gutter="12">
            <el-col v-for="field in section.fields" :key="field.key" :span="field.wide ? 24 : 12">
              <el-form-item :label="labels[field.key] || field.key">
                <el-date-picker
                  v-if="field.type === 'date'"
                  v-model="form[field.key]"
                  type="date"
                  value-format="YYYY-MM-DD"
                  placeholder="选择日期"
                  style="width: 100%"
                />
                <el-input-number
                  v-else-if="field.type === 'number'"
                  v-model="form[field.key]"
                  :min="0"
                  controls-position="right"
                  style="width: 100%"
                />
                <el-input v-else v-model="form[field.key]" :placeholder="'请输入' + (labels[field.key] || field.key)" />
              </el-form-item>
            </el-col>
          </el-row>
        </div>
      </el-form>
      <template #footer>
        <el-button @click="dialog = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="submit">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script>
import { api, msg } from '../api'

const LABELS = {
  projectName: '项目名称', projectNameEn: '英文名', repositoryUrl: '版本库地址',
  subProjectName: '子项目名称', subProjectNameEn: '子项目英文名',
  responsiblePerson: '负责人', projectStatus: '项目状态',
  testEnvironmentDeviceType: '测试环境设备类型', testEnvironmentValidityDate: '测试环境有效期',
  testEnvironmentIpPublic: '测试环境IP(公网)', testEnvironmentPortNat: '测试环境Port(NAT)',
  testEnvironmentIpHost: '测试环境IP(宿主机)', testEnvironmentPortHost: '测试环境Port(宿主机)',
  testEnvironmentIpVirtual: '测试环境IP(虚拟机)', testEnvironmentPortVirtual: '测试环境Port(虚拟机)',
  testEnvironmentNameContainer: '测试环境容器名', testEnvironmentPortContainer: '测试环境Port(容器)',
  productionDeviceType: '正式环境设备类型', productionValidityDate: '正式环境有效期',
  productionIpPublic: '正式环境IP(公网)', productionIpHost: '正式环境IP(宿主机)',
  productionPortHost: '正式环境Port(宿主机)', productionIpVirtual: '正式环境IP(虚拟机)',
  productionPortVirtual: '正式环境Port(虚拟机)', productionPortContainer: '正式环境Port(容器)',
  productionDomain: '正式环境域名'
}

const DATE_FIELDS = ['testEnvironmentValidityDate', 'productionValidityDate']
const NUMBER_FIELDS = [
  'testEnvironmentPortNat', 'testEnvironmentPortHost', 'testEnvironmentPortVirtual',
  'testEnvironmentPortContainer', 'productionPortHost', 'productionPortVirtual',
  'productionPortContainer'
]

const SECTIONS = [
  {
    title: '基本信息',
    fields: [
      { key: 'projectName' }, { key: 'projectNameEn' },
      { key: 'subProjectName' }, { key: 'subProjectNameEn' },
      { key: 'repositoryUrl', wide: true },
      { key: 'responsiblePerson' }, { key: 'projectStatus' }
    ]
  },
  {
    title: '测试环境',
    fields: [
      { key: 'testEnvironmentDeviceType' }, { key: 'testEnvironmentValidityDate' },
      { key: 'testEnvironmentIpPublic' }, { key: 'testEnvironmentPortNat' },
      { key: 'testEnvironmentIpHost' }, { key: 'testEnvironmentPortHost' },
      { key: 'testEnvironmentIpVirtual' }, { key: 'testEnvironmentPortVirtual' },
      { key: 'testEnvironmentNameContainer' }, { key: 'testEnvironmentPortContainer' }
    ]
  },
  {
    title: '正式环境',
    fields: [
      { key: 'productionDeviceType' }, { key: 'productionValidityDate' },
      { key: 'productionIpPublic' }, { key: 'productionIpHost' },
      { key: 'productionPortHost' }, { key: 'productionIpVirtual' },
      { key: 'productionPortVirtual' }, { key: 'productionPortContainer' },
      { key: 'productionDomain' }
    ]
  }
]

const allFields = SECTIONS.flatMap((s) => s.fields).map((field) => {
  let type = 'text'
  if (DATE_FIELDS.includes(field.key)) type = 'date'
  if (NUMBER_FIELDS.includes(field.key)) type = 'number'
  return { ...field, type }
})

const emptyForm = () => {
  const f = {}
  allFields.forEach((field) => { f[field.key] = null })
  return f
}

export default {
  name: 'Projects',
  data() {
    return {
      labels: LABELS,
      sections: SECTIONS,
      items: [],
      total: 0,
      page: 1,
      size: 20,
      loading: false,
      saving: false,
      dialog: false,
      editingId: 0,
      form: emptyForm(),
      filters: { q: '', projectName: '', responsiblePerson: '', projectStatus: '' }
    }
  },
  mounted() {
    const queryStatus = this.$route.query.project_status
    if (queryStatus) this.filters.projectStatus = queryStatus
    this.load(1)
  },
  methods: {
    async load(page) {
      this.page = page || 1
      this.loading = true
      try {
        const params = { ...this.filters, limit: this.size, offset: (this.page - 1) * this.size }
        const data = await api.projects.list(params)
        this.items = data.items || []
        this.total = data.total || 0
      } catch (e) {
        this.$message.error(msg(e))
      } finally {
        this.loading = false
      }
    },
    resetFilters() {
      this.filters = { q: '', projectName: '', responsiblePerson: '', projectStatus: '' }
      this.load(1)
    },
    openCreate() {
      this.editingId = 0
      this.form = emptyForm()
      this.dialog = true
    },
    openEdit(row) {
      this.editingId = row.id
      this.form = emptyForm()
      allFields.forEach((k) => { this.form[k.key] = row[k.key] ?? null })
      this.dialog = true
    },
    async submit() {
      this.saving = true
      try {
        const payload = { ...this.form }
        Object.keys(payload).forEach((k) => {
          if (payload[k] === '') payload[k] = null
        })
        if (this.editingId) {
          await api.projects.update(this.editingId, payload)
        } else {
          await api.projects.create(payload)
        }
        this.$message.success('已保存')
        this.dialog = false
        this.load(this.page)
      } catch (e) {
        this.$message.error(msg(e))
      } finally {
        this.saving = false
      }
    },
    remove(row) {
      this.$confirm(`确定删除项目「${row.projectName || row.id}」吗？此操作不可恢复。`, '删除项目', {
        type: 'warning'
      }).then(async () => {
        try {
          await api.projects.remove(row.id)
          this.$message.success('已删除')
          this.load(this.page)
        } catch (e) {
          this.$message.error(msg(e))
        }
      }).catch(() => {})
    }
  }
}
</script>

<style scoped>
.danger-text { color: var(--el-color-danger); }
</style>
