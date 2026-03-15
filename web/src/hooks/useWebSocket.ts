import { useEffect, useRef, useState, useCallback } from 'react'
import { useAuthStore } from '../store/authStore'
import { WSMessage } from '../types'

export function useWebSocket(onMessage?: (message: WSMessage) => void) {
  const [connected, setConnected] = useState(false)
  const wsRef = useRef<WebSocket | null>(null)
  const reconnectTimerRef = useRef<number | null>(null)
  const isConnectingRef = useRef(false)
  const { token } = useAuthStore()

  // 使用useCallback稳定onMessage引用
  const messageHandlerRef = useRef(onMessage)
  useEffect(() => {
    messageHandlerRef.current = onMessage
  }, [onMessage])

  useEffect(() => {
    if (!token) {
      // 如果没有token，关闭现有连接
      if (wsRef.current) {
        wsRef.current.close()
        wsRef.current = null
      }
      setConnected(false)
      return
    }

    // 如果已经有连接，先关闭
    if (wsRef.current) {
      wsRef.current.close()
      wsRef.current = null
    }

    // 如果正在连接，不重复连接
    if (isConnectingRef.current) {
      return
    }

    const connect = () => {
      // 如果已经有连接，不重复创建
      if (wsRef.current && wsRef.current.readyState === WebSocket.OPEN) {
        return
      }

      // 如果正在连接，不重复连接
      if (isConnectingRef.current) {
        return
      }

      isConnectingRef.current = true

      try {
        const wsUrl = `ws://localhost:8080/ws?token=${token}`
        const ws = new WebSocket(wsUrl)

        ws.onopen = () => {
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
            if (messageHandlerRef.current) {
              messageHandlerRef.current(message)
            }
          } catch (error) {
            console.error('解析WebSocket消息失败:', error)
          }
        }

        ws.onerror = (error) => {
          console.error('WebSocket错误:', error)
          setConnected(false)
          isConnectingRef.current = false
        }

        ws.onclose = (event) => {
          console.log('WebSocket连接已关闭', event.code, event.reason)
          setConnected(false)
          isConnectingRef.current = false
          
          // 只有在非正常关闭时才重连（不是手动关闭）
          if (event.code !== 1000 && token) {
            reconnectTimerRef.current = window.setTimeout(() => {
              connect()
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
      isConnectingRef.current = false
      if (reconnectTimerRef.current) {
        clearTimeout(reconnectTimerRef.current)
        reconnectTimerRef.current = null
      }
      if (wsRef.current) {
        // 使用1000正常关闭代码，避免触发重连
        wsRef.current.close(1000, '组件卸载')
        wsRef.current = null
      }
      setConnected(false)
    }
  }, [token]) // 移除onMessage依赖，使用ref

  return { connected }
}

