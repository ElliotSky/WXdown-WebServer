import { useState, useEffect } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { Table, Button, Select, Popconfirm, message, Tag, Progress, Badge, Typography } from 'antd'
import { DeleteOutlined, ReloadOutlined } from '@ant-design/icons'
import { taskApi } from '../../api/task'
import { useWebSocketContext } from '../../contexts/WebSocketContext'
import type { Task, TaskStatus, WSMessage } from '../../types'
import './Tasks.css'

const { Text } = Typography

const statusColors: Record<TaskStatus, string> = {
  pending: 'default',
  running: 'processing',
  completed: 'success',
  failed: 'error',
  cancelled: 'warning',
}

const statusTexts: Record<TaskStatus, string> = {
  pending: '等待中',
  running: '进行中',
  completed: '已完成',
  failed: '失败',
  cancelled: '已取消',
}

export default function Tasks() {
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(20)
  const [status, setStatus] = useState<TaskStatus | ''>('')
  const queryClient = useQueryClient()

  const { data, isLoading } = useQuery({
    queryKey: ['tasks', page, pageSize, status],
    queryFn: () => taskApi.getTasks({ page, page_size: pageSize, status: status || undefined }),
    refetchInterval: 3000,
  })

  const deleteMutation = useMutation({
    mutationFn: (id: number) => taskApi.deleteTask(id),
    onSuccess: () => {
      message.success('删除成功')
      queryClient.invalidateQueries({ queryKey: ['tasks'] })
    },
    onError: () => {
      message.error('删除失败')
    },
  })

  // WebSocket 实时更新
  const { subscribe } = useWebSocketContext()
  useEffect(() => {
    const unsubscribe = subscribe((wsMessage: WSMessage) => {
      if (wsMessage.type === 'task_progress' || wsMessage.type === 'task_completed' || wsMessage.type === 'task_failed') {
        queryClient.invalidateQueries({ queryKey: ['tasks'] })
      }
    })
    return unsubscribe
  }, [subscribe, queryClient])

  const columns = [
    {
      title: 'ID',
      dataIndex: 'id',
      key: 'id',
      width: 80,
    },
    {
      title: '任务类型',
      dataIndex: 'task_type',
      key: 'task_type',
      width: 100,
      render: (type: string) => (
        <Tag>{type === 'download' ? '下载' : '转换'}</Tag>
      ),
    },
    {
      title: '状态',
      dataIndex: 'status',
      key: 'status',
      width: 120,
      render: (status: TaskStatus) => (
        <Badge status={statusColors[status] as any} text={statusTexts[status]} />
      ),
    },
    {
      title: '进度',
      dataIndex: 'progress',
      key: 'progress',
      width: 150,
      render: (progress: number, record: Task) => (
        <Progress
          percent={progress}
          status={record.status === 'failed' ? 'exception' : 'active'}
          size="small"
        />
      ),
    },
    {
      title: 'URL / 文章',
      dataIndex: 'url',
      key: 'url',
      ellipsis: true,
      render: (url: string, record: Task) => {
        const hasUrl = url && url.trim() !== ''
        const hasArticle = record.task_type === 'convert' && record.article
        
        if (!hasUrl && !hasArticle) {
          return '-'
        }
        
        return (
          <div>
            {hasUrl && (
              <div style={{ marginBottom: hasArticle ? 4 : 0 }}>
                {url}
              </div>
            )}
            {hasArticle && record.article && (
              <div>
                <Text type="secondary" style={{ fontSize: '12px', display: 'block' }}>
                  {record.article.title}
                </Text>
              </div>
            )}
          </div>
        )
      },
    },
    {
      title: '进度信息',
      dataIndex: 'error_message',
      key: 'error_message',
      ellipsis: true,
      render: (msg: string, record: Task) => {
        if (!msg) return '-'
        // 根据状态显示不同颜色
        if (record.status === 'failed') {
          return <Text type="danger">{msg}</Text>
        } else if (record.status === 'completed') {
          return <Text type="success">{msg}</Text>
        }
        return <Text>{msg}</Text>
      },
    },
    {
      title: '创建时间',
      dataIndex: 'created_at',
      key: 'created_at',
      width: 180,
      render: (time: string) => new Date(time).toLocaleString('zh-CN'),
    },
    {
      title: '完成时间',
      dataIndex: 'completed_at',
      key: 'completed_at',
      width: 180,
      render: (time: string) => time ? new Date(time).toLocaleString('zh-CN') : '-',
    },
    {
      title: '操作',
      key: 'action',
      width: 100,
      render: (_: any, record: Task) => {
        const needsConfirm = record.status === 'running' || record.status === 'pending'

        const handleDelete = () => {
          deleteMutation.mutate(record.id)
        }

        if (needsConfirm) {
          return (
            <Popconfirm
              title="确定要删除这个进行中的任务吗？删除后任务将无法继续执行。"
              onConfirm={handleDelete}
              okText="确定"
              cancelText="取消"
            >
              <Button size="small" danger icon={<DeleteOutlined />}>
                删除
              </Button>
            </Popconfirm>
          )
        }

        return (
          <Button
            size="small"
            danger
            icon={<DeleteOutlined />}
            onClick={handleDelete}
          >
            删除
          </Button>
        )
      },
    },
  ]

  return (
    <div className="page-shell page-shell--hidden tasks-page">
      <div className="page-toolbar">
        <Select
          placeholder="筛选状态"
          className="tasks-page__status-filter"
          allowClear
          value={status || undefined}
          onChange={(value) => {
            setStatus(value || '')
            setPage(1)
          }}
        >
          <Select.Option value="pending">等待中</Select.Option>
          <Select.Option value="running">进行中</Select.Option>
          <Select.Option value="completed">已完成</Select.Option>
          <Select.Option value="failed">失败</Select.Option>
        </Select>
        <Button
          icon={<ReloadOutlined />}
          onClick={() => {
            queryClient.invalidateQueries({ queryKey: ['tasks'] })
          }}
        >
          刷新
        </Button>
      </div>

      <div className="page-table-region">
        <Table
          columns={columns}
          dataSource={data?.data?.list || []}
          loading={isLoading}
          rowKey="id"
          scroll={{ y: 'calc(100vh - 250px)' }}
          pagination={{
            current: page,
            pageSize: pageSize,
            total: data?.data?.total || 0,
            showSizeChanger: true,
            showTotal: (total) => `共 ${total} 条`,
            onChange: (page, size) => {
              setPage(page)
              setPageSize(size)
            },
          }}
        />
      </div>
    </div>
  )
}
