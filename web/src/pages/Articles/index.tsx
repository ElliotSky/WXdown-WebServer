import { useEffect, useState } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { Table, Button, Input, Space, Popconfirm, message, Modal, Card, List, Empty, Segmented, Row, Col, Typography, Badge } from 'antd'
import { DeleteOutlined, FilePdfOutlined, FileWordOutlined, ReloadOutlined, FolderOpenOutlined, InboxOutlined, SearchOutlined } from '@ant-design/icons'
import { articleApi } from '../../api/article'
import { taskApi } from '../../api/task'
import { useWebSocketContext } from '../../contexts/WebSocketContext'
import type { Article, WSMessage } from '../../types'
import type { ColumnsType } from 'antd/es/table'
import './Articles.css'

const { Text } = Typography

/* ── 辅助：精确删除 converting 中某篇文章的某种类型 ── */
function removeConverting(
  prev: Record<number, { pdf?: boolean; word?: boolean }>,
  articleId: number,
  type?: 'pdf' | 'word',
): Record<number, { pdf?: boolean; word?: boolean }> {
  if (!prev[articleId]) return prev
  const next = { ...prev }
  if (type) {
    delete next[articleId][type]
  } else {
    delete next[articleId]         // 没有指定类型时清除全部
    return next
  }
  if (Object.keys(next[articleId]).length === 0) delete next[articleId]
  return next
}

export default function Articles() {
  const [page, setPage] = useState(1)
  const [pageSize, setPageSize] = useState(20)
  const [selectedFolder, setSelectedFolder] = useState<string>('')
  const [keyword, setKeyword] = useState('')
  const [searchInput, setSearchInput] = useState('')
  const [folderSearchKeyword, setFolderSearchKeyword] = useState('')
  const [archivedView, setArchivedView] = useState(false)
  const [previewVisible, setPreviewVisible] = useState(false)
  const [previewUrl, setPreviewUrl] = useState<string>('')
  const [previewTitle, setPreviewTitle] = useState<string>('')
  // 本地"正在转换"标记，用于即时 UI 反馈
  const [converting, setConverting] = useState<Record<number, { pdf?: boolean; word?: boolean }>>({})
  const queryClient = useQueryClient()

  /* ── 1. 文章列表 ── */
  const { data, isLoading } = useQuery({
    queryKey: ['articles', page, pageSize, selectedFolder, keyword, archivedView],
    queryFn: () => articleApi.getArticles({
      page,
      page_size: pageSize,
      folder: selectedFolder,
      keyword,
      archived: archivedView,
    }),
    enabled: !!selectedFolder,
  })

  const { data: foldersData, isLoading: foldersLoading } = useQuery({
    queryKey: ['folders', archivedView],
    queryFn: () => articleApi.getFolders({ archived: archivedView }),
  })

  /* ── 2. 运行中的转换任务（仅用于刷新页面后恢复状态） ── */
  const { data: runningTasksData } = useQuery({
    queryKey: ['converting-tasks'],
    queryFn: () => taskApi.getTasks({ page: 1, page_size: 100, status: 'running' }),
    refetchInterval: 5000,
  })

  /* ── 3. WebSocket：任务完成/失败时立即清除 converting 标记并刷新列表 ── */
  const { subscribe } = useWebSocketContext()
  useEffect(() => {
    const unsub = subscribe((msg: WSMessage) => {
      if (msg.type !== 'task_completed' && msg.type !== 'task_failed') return
      const d = msg.data as any
      if (!d?.article_id) return

      // 清除本地 converting 标记
      setConverting((prev) => removeConverting(prev, d.article_id, d.convert_type))
      // 刷新查询，让列表获取最新 has_pdf/has_word
      queryClient.invalidateQueries({ queryKey: ['converting-tasks'] })
      queryClient.invalidateQueries({ queryKey: ['articles'] })
    })
    return unsub
  }, [subscribe, queryClient])

  /* ── 4. 兜底：文章列表刷新后，如果文章已有文件则清除残留的 converting 标记 ── */
  useEffect(() => {
    const articles = data?.data?.list || []
    setConverting((prev) => {
      let next = prev
      let changed = false
      for (const a of articles) {
        if (!next[a.id]) continue
        if (a.has_pdf && next[a.id].pdf) {
          if (!changed) { next = { ...prev }; changed = true }
          delete next[a.id].pdf
        }
        if (a.has_word && next[a.id].word) {
          if (!changed) { next = { ...prev }; changed = true }
          delete next[a.id].word
        }
        if (changed && next[a.id] && Object.keys(next[a.id]).length === 0) {
          delete next[a.id]
        }
      }
      return changed ? next : prev
    })
  }, [data])

  /* ── 5. 判断按钮是否应显示 loading ── */
  const isConverting = (articleId: number, type: 'pdf' | 'word'): boolean => {
    // 优先：本地即时标记
    if (converting[articleId]?.[type]) return true
    // 兜底：后端仍有运行中的转换任务（刷新页面后恢复）
    return (runningTasksData?.data?.list || []).some(
      (t) =>
        t.task_type === 'convert' &&
        t.article_id === articleId &&
        t.convert_type === type &&
        (t.status === 'pending' || t.status === 'running'),
    )
  }

  /* ── Mutations ── */
  const deleteMutation = useMutation({
    mutationFn: (id: number) => articleApi.deleteArticle(id),
    onSuccess: () => {
      message.success('删除成功')
      queryClient.invalidateQueries({ queryKey: ['articles'] })
    },
    onError: () => message.error('删除失败'),
  })

  const convertMutation = useMutation({
    mutationFn: ({ id, type }: { id: number; type: 'pdf' | 'word' }) =>
      articleApi.convertArticle(id, type),
    onMutate: ({ id, type }) => {
      // 即时标记为"转换中"
      setConverting((prev) => ({ ...prev, [id]: { ...prev[id], [type]: true } }))
    },
    onSuccess: (_, { type }) => {
      message.success(`${type.toUpperCase()} 转换任务已创建`)
      queryClient.invalidateQueries({ queryKey: ['converting-tasks'] })
    },
    onError: (err: any, { id, type }) => {
      setConverting((prev) => removeConverting(prev, id, type))
      message.error(err?.message || err?.error || '转换失败')
    },
  })

  const archiveMutation = useMutation({
    mutationFn: (id: number) => articleApi.archiveArticle(id),
    onSuccess: () => {
      message.success('文章已归档')
      queryClient.invalidateQueries({ queryKey: ['articles'] })
      queryClient.invalidateQueries({ queryKey: ['folders'] })
    },
    onError: (err: any) => message.error(err?.message || '归档失败'),
  })

  const unarchiveMutation = useMutation({
    mutationFn: (id: number) => articleApi.unarchiveArticle(id),
    onSuccess: () => {
      message.success('文章已恢复')
      queryClient.invalidateQueries({ queryKey: ['articles'] })
      queryClient.invalidateQueries({ queryKey: ['folders'] })
    },
    onError: (err: any) => message.error(err?.message || '恢复失败'),
  })

  useEffect(() => {
    const folders = foldersData?.data?.folders || []
    if (selectedFolder && !folders.some((item) => item.folder === selectedFolder)) {
      setSelectedFolder('')
      setPage(1)
    }
  }, [foldersData, selectedFolder])

  const handleRefresh = () => {
    queryClient.invalidateQueries({ queryKey: ['articles'] })
    queryClient.invalidateQueries({ queryKey: ['folders'] })
  }

  const handleArchiveToggle = (record: Article) => {
    if (record.is_archived) {
      unarchiveMutation.mutate(record.id)
    } else {
      archiveMutation.mutate(record.id)
    }
  }

  const formatFileSize = (size: number) => {
    if (size < 1024) return `${size} B`
    if (size < 1024 * 1024) return `${(size / 1024).toFixed(2)} KB`
    return `${(size / 1024 / 1024).toFixed(2)} MB`
  }

  const isUpdatingArchive = (record: Article) =>
    (archiveMutation.isPending && archiveMutation.variables === record.id) ||
    (unarchiveMutation.isPending && unarchiveMutation.variables === record.id)

  const columns: ColumnsType<Article> = [
    {
      title: '文章信息',
      key: 'article_info',
      render: (_: unknown, record: Article) => (
        <div className="articles-page__article-info">
          <Text strong className="articles-page__article-title">
            {record.title || '未命名文章'}
          </Text>
          <Space size={[8, 4]} wrap>
            <Text type="secondary">作者：{record.author || '-'}</Text>
            <Text type="secondary">大小：{formatFileSize(record.file_size)}</Text>
            <Text type="secondary">
              {archivedView ? '归档：' : '创建：'}
              {new Date((archivedView ? record.archived_at : record.created_at) || record.created_at).toLocaleString('zh-CN')}
            </Text>
          </Space>
        </div>
      ),
    },
    {
      title: '预览 / Word',
      key: 'preview_word',
      width: 260,
      render: (_: unknown, record: Article) => (
        <Space direction="vertical" size="small" className="articles-page__btn-group">
          <Space size="small" wrap>
            <Button
              size="small"
              className="articles-page__soft-btn articles-page__soft-btn--primary"
              onClick={() => {
                if (record.original_url) {
                  window.open(record.original_url, '_blank')
                } else {
                  message.error('原始链接不存在')
                }
              }}
            >
              阅读原文
            </Button>
            <Button
              size="small"
              className="articles-page__soft-btn articles-page__soft-btn--primary"
              onClick={() => {
                setPreviewUrl(articleApi.getPreviewUrl(record.id))
                setPreviewTitle(record.title)
                setPreviewVisible(true)
              }}
            >
              预览 HTML
            </Button>
          </Space>
          <Space size="small" wrap>
            {record.has_pdf ? (
              <Button
                size="small"
                icon={<FilePdfOutlined />}
                className="articles-page__soft-btn articles-page__soft-btn--success"
                onClick={() => {
                  const pdfUrl = articleApi.getPdfPreviewUrl(record)
                  if (pdfUrl) {
                    window.open(pdfUrl, '_blank')
                  } else {
                    message.error('PDF 文件路径无效')
                  }
                }}
              >
                预览 PDF
              </Button>
            ) : (
              <Button
                size="small"
                icon={<FilePdfOutlined />}
                className="articles-page__soft-btn articles-page__soft-btn--primary"
                loading={isConverting(record.id, 'pdf')}
                disabled={isConverting(record.id, 'pdf')}
                onClick={() => convertMutation.mutate({ id: record.id, type: 'pdf' })}
              >
                生成 PDF
              </Button>
            )}
            {record.has_word ? (
              <Button
                size="small"
                icon={<FileWordOutlined />}
                className="articles-page__soft-btn articles-page__soft-btn--primary"
                onClick={() => {
                  const url = articleApi.getWordPreviewUrl(record)
                  if (url) {
                    window.open(url, '_blank')
                  } else {
                    message.error('Word 文件路径无效')
                  }
                }}
              >
                下载 Word
              </Button>
            ) : (
              <Button
                size="small"
                icon={<FileWordOutlined />}
                className="articles-page__soft-btn articles-page__soft-btn--muted"
                loading={isConverting(record.id, 'word')}
                disabled={isConverting(record.id, 'word')}
                onClick={() => convertMutation.mutate({ id: record.id, type: 'word' })}
              >
                生成 Word
              </Button>
            )}
          </Space>
        </Space>
      ),
    },
    {
      title: '操作',
      key: 'action',
      width: 170,
      render: (_: unknown, record: Article) => (
        <Space size="small" wrap>
          <Popconfirm
            title={record.is_archived ? '确定要恢复这篇文章吗？' : '确定要归档这篇文章吗？'}
            onConfirm={() => handleArchiveToggle(record)}
          >
            <Button
              size="small"
              className="articles-page__soft-btn articles-page__soft-btn--primary"
              loading={isUpdatingArchive(record)}
            >
              {record.is_archived ? '恢复' : '归档'}
            </Button>
          </Popconfirm>
          <Popconfirm
            title="确定要删除这篇文章吗？"
            onConfirm={() => deleteMutation.mutate(record.id)}
          >
            <Button size="small" type="text" danger icon={<DeleteOutlined />}>
              删除
            </Button>
          </Popconfirm>
        </Space>
      ),
    },
  ]

  const folders = foldersData?.data?.folders || []
  
  // 过滤目录列表
  const filteredFolders = folders.filter((folder) => {
    if (!folderSearchKeyword) return true
    return folder.folder.toLowerCase().includes(folderSearchKeyword.toLowerCase())
  })
  
  // 计算总文章数
  const totalArticles = folders.reduce((sum, folder) => sum + folder.count, 0)

  return (
    <div className="page-shell page-shell--hidden articles-page">
      <div className="page-toolbar">
        <Segmented
          value={archivedView ? 'archived' : 'active'}
          options={[
            { label: '当前文章', value: 'active' },
            { label: '已归档', value: 'archived' },
          ]}
          onChange={(value) => {
            const nextArchived = value === 'archived'
            setArchivedView(nextArchived)
            setSelectedFolder('')
            setPage(1)
            setFolderSearchKeyword('')
          }}
        />
        <Input.Search
          placeholder="搜索标题或作者"
          className="articles-page__search"
          value={searchInput}
          onChange={(e) => setSearchInput(e.target.value)}
          onSearch={(value) => {
            setKeyword(value)
            setPage(1)
          }}
          allowClear
        />
        <Button
          icon={<ReloadOutlined />}
          onClick={handleRefresh}
        >
          刷新
        </Button>
      </div>

      <Row gutter={16} className="articles-page__layout">
        <Col xs={24} md={8} lg={6} className="articles-page__column">
          <Card 
            title={archivedView ? '归档目录' : '公众号目录'}
            className="articles-page__folder-card"
            extra={
              folders.length > 5 && (
                <Input
                  size="small"
                  placeholder="搜索目录"
                  prefix={<SearchOutlined />}
                  value={folderSearchKeyword}
                  onChange={(e) => setFolderSearchKeyword(e.target.value)}
                  allowClear
                  style={{ width: 120 }}
                />
              )
            }
          >
            {folders.length > 0 ? (
              <>
                {filteredFolders.length > 0 ? (
                  <List
                    loading={foldersLoading}
                    dataSource={filteredFolders}
                    renderItem={(item) => {
                      const isActive = item.folder === selectedFolder
                      return (
                        <List.Item
                          className={`articles-page__folder-item${isActive ? ' articles-page__folder-item--active' : ''}`}
                          onClick={() => {
                            setSelectedFolder(item.folder)
                            setPage(1)
                          }}
                        >
                          <div className="articles-page__folder-item-content">
                            <Space>
                              <FolderOpenOutlined className={`articles-page__folder-icon ${isActive ? 'articles-page__folder-icon--active' : ''}`} />
                              <Text strong={isActive} className="articles-page__folder-name">{item.folder}</Text>
                            </Space>
                            <Badge count={item.count} showZero style={{ backgroundColor: isActive ? '#1677ff' : '#8c8c8c' }} />
                          </div>
                        </List.Item>
                      )
                    }}
                  />
                ) : (
                  <Empty
                    image={Empty.PRESENTED_IMAGE_SIMPLE}
                    description="未找到匹配的目录"
                    className="articles-page__empty"
                  />
                )}
                {totalArticles > 0 && (
                  <div className="articles-page__folder-footer">
                    <Text type="secondary" style={{ fontSize: '12px' }}>
                      共 {folders.length} 个目录，{totalArticles} 篇文章
                    </Text>
                  </div>
                )}
              </>
            ) : (
              <Empty
                image={Empty.PRESENTED_IMAGE_SIMPLE}
                description={archivedView ? '暂无归档目录' : '暂无公众号目录'}
                className="articles-page__empty"
              />
            )}
          </Card>
        </Col>

        <Col xs={24} md={16} lg={18} className="articles-page__column">
          <Card className="articles-page__table-card">
            {selectedFolder ? (
              <Table
                columns={columns}
                dataSource={data?.data?.list || []}
                loading={isLoading}
                rowKey="id"
                size="small"
                className="compact-table articles-page__table"
                scroll={{ y: 'calc(100vh - 250px)' }}
                pagination={{
                  current: page,
                  pageSize: pageSize,
                  total: data?.data?.total || 0,
                  showSizeChanger: true,
                  showTotal: (total) => `共 ${total} 篇`,
                  onChange: (nextPage, size) => {
                    setPage(nextPage)
                    setPageSize(size)
                  },
                  size: 'small',
                }}
              />
            ) : (
              <Empty
                image={<InboxOutlined className="articles-page__empty-icon" />}
                description={archivedView ? '请先点击左侧归档目录查看文章' : '请先点击左侧公众号目录查看文章'}
              />
            )}
          </Card>
        </Col>
      </Row>

      <Modal
        title={previewTitle}
        open={previewVisible}
        onCancel={() => setPreviewVisible(false)}
        footer={null}
        width={677}
        style={{ top: 20 }}
        styles={{ body: { height: 'calc(100vh - 120px)', padding: 0 } }}
        destroyOnHidden
      >
        <iframe
          src={previewUrl}
          className="articles-page__preview-frame"
          title="文章预览"
          sandbox=""
        />
      </Modal>
    </div>
  )
}
