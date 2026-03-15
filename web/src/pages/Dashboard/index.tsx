import { useQuery } from '@tanstack/react-query'
import { Card, Row, Col, Statistic, Spin } from 'antd'
import { FileTextOutlined, DownloadOutlined, CheckCircleOutlined, ClockCircleOutlined } from '@ant-design/icons'
import { articleApi } from '../../api/article'
import { taskApi } from '../../api/task'
import './Dashboard.css'

export default function Dashboard() {
  const { data: articlesData, isLoading: articlesLoading } = useQuery({
    queryKey: ['articles', 'dashboard'],
    queryFn: () => articleApi.getArticles({ page: 1, page_size: 1 }),
  })

  const { data: tasksData, isLoading: tasksLoading } = useQuery({
    queryKey: ['tasks', 'dashboard'],
    queryFn: () => taskApi.getTasks({ page: 1, page_size: 100 }),
  })

  const totalArticles = articlesData?.data?.total || 0
  const totalTasks = tasksData?.data?.total || 0
  const completedTasks = tasksData?.data?.list?.filter(t => t.status === 'completed').length || 0
  const runningTasks = tasksData?.data?.list?.filter(t => t.status === 'running' || t.status === 'pending').length || 0

  if (articlesLoading || tasksLoading) {
    return <Spin size="large" className="dashboard-page__loading" />
  }

  return (
    <div className="page-shell page-shell--scroll dashboard-page">
      <h1 className="page-title">仪表盘</h1>
      <Row gutter={[16, 16]} style={{ margin: 0 }}>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title="文章总数"
              value={totalArticles}
              prefix={<FileTextOutlined />}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title="任务总数"
              value={totalTasks}
              prefix={<DownloadOutlined />}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title="已完成任务"
              value={completedTasks}
              prefix={<CheckCircleOutlined />}
              valueStyle={{ color: '#3f8600' }}
            />
          </Card>
        </Col>
        <Col xs={24} sm={12} lg={6}>
          <Card>
            <Statistic
              title="进行中任务"
              value={runningTasks}
              prefix={<ClockCircleOutlined />}
              valueStyle={{ color: '#1890ff' }}
            />
          </Card>
        </Col>
      </Row>
    </div>
  )
}
