import { useEffect } from 'react'
import { useMutation, useQuery } from '@tanstack/react-query'
import { Card, Input, Button, Form, message as antdMessage, Space, Typography, AutoComplete, Collapse } from 'antd'
import { DownloadOutlined, PlusOutlined, MinusCircleOutlined, InfoCircleOutlined } from '@ant-design/icons'
import { articleApi } from '../../api/article'
import { useWebSocketContext } from '../../contexts/WebSocketContext'
import { WSMessage } from '../../types'
import './Download.css'

const { Text } = Typography

export default function Download() {
  const [form] = Form.useForm()

  // 获取文件夹列表
  const { data: foldersData } = useQuery({
    queryKey: ['folders'],
    queryFn: () => articleApi.getFolders({ archived: false }),
  })

  const folderOptions = foldersData?.data?.folders?.map(folder => ({
    value: folder.folder,
    label: `${folder.folder} (${folder.count}篇)`,
  })) || []

  const downloadMutation = useMutation({
    mutationFn: (data: { urls: string[]; folder?: string }) => {
      const validUrls = data.urls.filter(url => url.trim())
      if (validUrls.length === 1) {
        // 单个下载
        return articleApi.downloadArticle({ url: validUrls[0], folder: data.folder })
      } else {
        // 批量下载
        return articleApi.batchDownload({ urls: validUrls, folder: data.folder })
      }
    },
    onSuccess: (response: any) => {
      const successCount = response.data?.success || 1
      if (successCount === 1) {
        antdMessage.success('下载任务已创建')
      } else {
        antdMessage.success(`成功创建 ${successCount} 个下载任务`)
      }
      form.resetFields()
      form.setFieldsValue({ urls: [''] })
    },
    onError: (error: any) => {
      const errorMsg = error?.response?.data?.message || '创建下载任务失败'
      if (error?.response?.status === 409) {
        // 重复URL
        antdMessage.warning(errorMsg)
      } else {
        antdMessage.error(errorMsg)
      }
    },
  })

  // WebSocket 消息处理
  const { subscribe } = useWebSocketContext()
  useEffect(() => {
    const unsubscribe = subscribe((wsMessage: WSMessage) => {
      if (wsMessage.type === 'task_completed') {
        antdMessage.success('下载完成')
      } else if (wsMessage.type === 'task_failed') {
        const errorMsg = (wsMessage.data as any)?.error_message || '未知错误'
        antdMessage.error(`下载失败: ${errorMsg}`)
      }
    })
    return unsubscribe
  }, [subscribe])

  const onDownload = (values: { urls?: string[]; folder?: string }) => {
    const validUrls = (values.urls || []).filter(url => url && url.trim())
    if (validUrls.length === 0) {
      antdMessage.warning('请至少输入一个文章URL')
      return
    }
    downloadMutation.mutate({ urls: validUrls, folder: values.folder })
  }

  return (
    <div className="page-shell page-shell--scroll download-page">
      <h1 className="page-title">下载文章</h1>

      <div
        style={{
          width: 'clamp(760px, 72vw, 1280px)',
          maxWidth: '100%',
          margin: '0 auto',
        }}
      >
        <Card className="page-card--flush">
          <div style={{ maxWidth: 920, margin: '0 auto' }}>
            <Form form={form} onFinish={onDownload} layout="vertical" size="large">
              <Form.Item 
                label={<span style={{ fontSize: '15px', fontWeight: 500 }}>文章URL</span>} 
                className="download-page__form-item"
              >
                <Form.List name="urls" initialValue={['']}>
                  {(fields, { add, remove }) => (
                    <>
                      {fields.map((field) => {
                        const { key, ...restField } = field
                        return (
                          <Space key={key} className="download-page__url-row" align="baseline" style={{ width: '100%', marginBottom: 12 }}>
                            <Form.Item
                              {...restField}
                              rules={[{ required: true, message: '请输入URL' }]}
                              style={{ flex: 1, marginBottom: 0}}
                            >
                              <Input
                                placeholder="请输入微信公众号文章URL，例如：https://mp.weixin.qq.com/s/xxx"
                                style={{
                                  height: 44,
                                  fontSize: 14,
                                  width: '100%',
                                  minWidth: 'clamp(360px, 56vw, 560px)',
                                }}
                              />
                            </Form.Item>
                            {fields.length > 1 && (
                              <Button
                                type="text"
                                danger
                                icon={<MinusCircleOutlined />}
                                onClick={() => remove(field.name)}
                                style={{ flexShrink: 0 }}
                              />
                            )}
                          </Space>
                        )
                      })}
                      <Form.Item className="download-page__form-item">
                        <Button
                          type="dashed"
                          onClick={() => add()}
                          icon={<PlusOutlined />}
                          style={{
                            height: 40,
                            fontSize: 14,
                            width: '100%',
                            maxWidth: 260,
                          }}
                        >
                          添加URL
                        </Button>
                      </Form.Item>
                    </>
                  )}
                </Form.List>
              </Form.Item>

              <Form.Item 
                name="folder" 
                label={<span style={{ fontSize: '15px', fontWeight: 500 }}>文件夹（可选）</span>}
                className="download-page__form-item"
                tooltip="留空将使用文章标题作为文件夹名，或选择已有文件夹"
              >
                <AutoComplete
                  options={folderOptions}
                  placeholder="输入文件夹名或选择已有文件夹"
                  allowClear
                  size="small"
                  style={{ height: 44, width: '100%', maxWidth: 260}}
                  filterOption={(inputValue, option) =>
                    option?.value?.toLowerCase().includes(inputValue.toLowerCase()) ?? false
                  }
                />
              </Form.Item>

              <Form.Item className="download-page__form-item--last" style={{ marginTop: 8 }}>
                <Button
                  type="primary"
                  htmlType="submit"
                  icon={<DownloadOutlined />}
                  loading={downloadMutation.isPending}
                  size="large"
                  style={{
                    height: 38,
                    fontSize: 15,
                    fontWeight: 500,
                    width: '100%',
                    maxWidth: 240,
                    marginRight: 'auto',
                    display: 'block',
                  }}
                >
                  开始下载
                </Button>
              </Form.Item>
            </Form>

            <div style={{ marginTop: 16 }}>
              <Collapse bordered={false} defaultActiveKey={[]} style={{ background: 'transparent' }}>
                <Collapse.Panel
                  key="usage"
                  header={
                    <Space>
                      <InfoCircleOutlined style={{ color: '#1890ff' }} />
                      <span style={{ fontSize: '14px', fontWeight: 500 }}>使用说明</span>
                    </Space>
                  }
                >
                  <Space direction="vertical" size="small" style={{ width: '100%' }}>
                    <Text type="secondary" style={{ fontSize: '13px', lineHeight: '22px' }}>
                      1. 支持单个或批量粘贴微信公众号文章 URL，系统会自动识别并创建下载任务。
                    </Text>
                    <Text type="secondary" style={{ fontSize: '13px', lineHeight: '22px' }}>
                      2. 可输入新的文件夹名，或从下拉列表选择已有文件夹，用于归档文章。
                    </Text>
                    <Text type="secondary" style={{ fontSize: '13px', lineHeight: '22px' }}>
                      3. 若文件夹留空，系统会以文章标题自动创建对应目录。
                    </Text>
                    <Text type="secondary" style={{ fontSize: '13px', lineHeight: '22px' }}>
                      4. 下载进度与状态可在「任务列表」中实时查看。
                    </Text>
                    <Text type="secondary" style={{ fontSize: '13px', lineHeight: '22px' }}>
                      5. 已下载的 URL 会被智能跳过，避免重复处理。
                    </Text>
                  </Space>
                </Collapse.Panel>
              </Collapse>
            </div>
          </div>
        </Card>
      </div>
    </div>
  )
}
