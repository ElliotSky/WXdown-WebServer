import { useEffect } from 'react'
import { useMutation, useQuery } from '@tanstack/react-query'
import { Card, Input, Button, Form, message as antdMessage, Space, Typography, AutoComplete, Row, Col, Divider } from 'antd'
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

      <Row gutter={24} style={{ maxWidth: 1400, margin: '0 auto' }}>
        {/* 左侧：表单区域 */}
        <Col xs={24} lg={16}>
          <Card className="page-card--flush" style={{ height: '100%' }}>
            <Form form={form} onFinish={onDownload} layout="vertical" size="large">
              <Form.Item 
                label={<span style={{ fontSize: '15px', fontWeight: 500 }}>文章URL</span>} 
                className="download-page__form-item"
              >
                <Form.List name="urls" initialValue={['']}>
                  {(fields, { add, remove }) => (
                    <>
                      {fields.map((field, index) => {
                        const { key, ...restField } = field
                        return (
                          <Space key={key} className="download-page__url-row" align="baseline" style={{ width: '100%', marginBottom: 12 }}>
                            <Form.Item
                              {...restField}
                              rules={[{ required: true, message: '请输入URL' }]}
                              style={{ flex: 1, marginBottom: 0 }}
                            >
                              <Input
                                placeholder="请输入微信公众号文章URL，例如：https://mp.weixin.qq.com/s/xxx"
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
                          block
                          icon={<PlusOutlined />}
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
                  block
                  size="large"
                  style={{ height: '48px', fontSize: '16px', fontWeight: 500 }}
                >
                  开始下载
                </Button>
              </Form.Item>
            </Form>
          </Card>
        </Col>

        {/* 右侧：使用说明 */}
        <Col xs={24} lg={8}>
          <Card 
            className="page-card--flush" 
            style={{ height: '100%' }}
            title={
              <Space>
                <InfoCircleOutlined style={{ color: '#1890ff' }} />
                <span style={{ fontSize: '15px', fontWeight: 500 }}>使用说明</span>
              </Space>
            }
          >
            <Space direction="vertical" size="middle" style={{ width: '100%' }}>
              <div>
                <Text strong style={{ fontSize: '14px', color: '#262626' }}>单个或批量下载</Text>
                <br />
                <Text type="secondary" style={{ fontSize: '13px', lineHeight: '22px' }}>
                  输入一个或多个文章URL，系统会自动识别并处理
                </Text>
              </div>
              
              <Divider style={{ margin: '12px 0' }} />
              
              <div>
                <Text strong style={{ fontSize: '14px', color: '#262626' }}>文件夹管理</Text>
                <br />
                <Text type="secondary" style={{ fontSize: '13px', lineHeight: '22px' }}>
                  可以手动输入新文件夹名，或从下拉列表选择已有文件夹
                </Text>
              </div>
              
              <Divider style={{ margin: '12px 0' }} />
              
              <div>
                <Text strong style={{ fontSize: '14px', color: '#262626' }}>自动命名</Text>
                <br />
                <Text type="secondary" style={{ fontSize: '13px', lineHeight: '22px' }}>
                  留空文件夹时，将使用文章标题作为文件夹名
                </Text>
              </div>
              
              <Divider style={{ margin: '12px 0' }} />
              
              <div>
                <Text strong style={{ fontSize: '14px', color: '#262626' }}>下载进度</Text>
                <br />
                <Text type="secondary" style={{ fontSize: '13px', lineHeight: '22px' }}>
                  可在"任务列表"页面查看实时下载进度
                </Text>
              </div>
              
              <Divider style={{ margin: '12px 0' }} />
              
              <div>
                <Text strong style={{ fontSize: '14px', color: '#262626' }}>智能检测</Text>
                <br />
                <Text type="secondary" style={{ fontSize: '13px', lineHeight: '22px' }}>
                  系统会自动检测并跳过已下载的URL，避免重复下载
                </Text>
              </div>
            </Space>
          </Card>
        </Col>
      </Row>
    </div>
  )
}
