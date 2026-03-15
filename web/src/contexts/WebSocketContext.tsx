import { createContext, useContext, useEffect, useRef, useState, ReactNode } from 'react'
import { useAuthStore } from '../store/authStore'
import { WSMessage } from '../types'

interface WebSocketContextType {
  connected: boolean
  sendMessage: (message: any) => void
  subscribe: (callback: (message: WSMessage) => void) => () => void
}

const WebSocketContext = createContext<WebSocketContextType | null>(null)

export function useWebSocketContext() {
  const context = useContext(WebSocketContext)
  if (!context) {
    throw new Error('useWebSocketContext must be used within WebSocketProvider')
  }
  return context
}

interface WebSocketProviderProps {
  children: ReactNode
}

export function WebSocketProvider({ children }: WebSocketProviderProps) {
  const [connected, setConnected] = useState(false)
  const wsRef = useRef<WebSocket | null>(null)
  const reconnectTimerRef = useRef<number | null>(null)
  const isConnectingRef = useRef(false)
  const subscribersRef = useRef<Set<(message: WSMessage) => void>>(new Set())
  const shouldConnectRef = useRef(true)
  const { token } = useAuthStore()

  useEffect(() => {
    if (!token) {
      // 如果没有token，关闭现有连接
      if (wsRef.current) {
        const ws = wsRef.current
        if (ws.readyState === WebSocket.OPEN || ws.readyState === WebSocket.CONNECTING) {
          ws.close(1000, 'No token')
        }
        wsRef.current = null
      }
      setConnected(false)
      shouldConnectRef.current = false
      return
    }

    shouldConnectRef.current = true

    const connect = () => {
      // 检查是否应该连接
      if (!shouldConnectRef.current) {
        return
      }

      // 如果已经有打开的连接，不重复创建
      if (wsRef.current && wsRef.current.readyState === WebSocket.OPEN) {
        return
      }

      // 如果正在连接，不重复连接
      if (isConnectingRef.current) {
        return
      }

      // 如果已有连接但处于关闭状态，先清理
      if (wsRef.current) {
        const oldWs = wsRef.current
        // 移除旧的事件监听器，避免内存泄漏
        oldWs.onopen = null
        oldWs.onmessage = null
        oldWs.onerror = null
        oldWs.onclose = null
        if (oldWs.readyState === WebSocket.OPEN || oldWs.readyState === WebSocket.CONNECTING) {
          oldWs.close(1000, 'Reconnecting')
        }
        wsRef.current = null
      }

      isConnectingRef.current = true

      try {
        const wsUrl = `ws://localhost:8080/ws?token=${token}`
        const ws = new WebSocket(wsUrl)

        ws.onopen = () => {
          if (!shouldConnectRef.current) {
            // 如果已经不应该连接了，立即关闭
            ws.close(1000, 'Cancelled')
            return
          }
          console.log('WebSocket连接已建立')
          setConnected(true)
          isConnectingRef.current = false
          if (reconnectTimerRef.current) {
            clearTimeout(reconnectTimerRef.current)
            reconnectTimerRef.current = null
          }
        }

        ws.onmessage = (event) => {
          try {
            const message: WSMessage = JSON.parse(event.data)
            // 通知所有订阅者
            subscribersRef.current.forEach(callback => {
              try {
                callback(message)
              } catch (error) {
                console.error('WebSocket消息处理错误:', error)
              }
            })
          } catch (error) {
            console.error('解析WebSocket消息失败:', error)
          }
        }

        ws.onerror = (error) => {
          // 只在连接建立后记录错误，避免开发模式下的双重渲染导致的误报
          if (ws.readyState === WebSocket.OPEN) {
            console.error('WebSocket错误:', error)
          }
          setConnected(false)
          isConnectingRef.current = false
        }

        ws.onclose = (event) => {
          // 只在非正常关闭时记录日志
          if (event.code !== 1000) {
            console.log('WebSocket连接已关闭', event.code, event.reason)
          }
          setConnected(false)
          isConnectingRef.current = false
          
          // 只有在非正常关闭且应该连接时才重连（不是手动关闭）
          if (event.code !== 1000 && shouldConnectRef.current && token) {
            reconnectTimerRef.current = window.setTimeout(() => {
              if (shouldConnectRef.current) {
                connect()
              }
            }, 3000)
          }
        }

        wsRef.current = ws
      } catch (error) {
        console.error('WebSocket连接失败:', error)
        setConnected(false)
        isConnectingRef.current = false
      }
    }

    connect()

    return () => {
      shouldConnectRef.current = false
      isConnectingRef.current = false
      
      if (reconnectTimerRef.current) {
        clearTimeout(reconnectTimerRef.current)
        reconnectTimerRef.current = null
      }
      
      if (wsRef.current) {
        const ws = wsRef.current
        // 移除事件监听器
        ws.onopen = null
        ws.onmessage = null
        ws.onerror = null
        ws.onclose = null
        
        // 只有在连接已打开或正在连接时才关闭
        if (ws.readyState === WebSocket.OPEN || ws.readyState === WebSocket.CONNECTING) {
          ws.close(1000, '组件卸载')
        }
        wsRef.current = null
      }
      
      setConnected(false)
    }
  }, [token])

  const sendMessage = (message: any) => {
    if (wsRef.current && wsRef.current.readyState === WebSocket.OPEN) {
      wsRef.current.send(JSON.stringify(message))
    } else {
      console.warn('WebSocket未连接，无法发送消息')
    }
  }

  const subscribe = (callback: (message: WSMessage) => void) => {
    subscribersRef.current.add(callback)
    // 返回取消订阅函数
    return () => {
      subscribersRef.current.delete(callback)
    }
  }

  return (
    <WebSocketContext.Provider value={{ connected, sendMessage, subscribe }}>
      {children}
    </WebSocketContext.Provider>
  )
}

