import { environment } from '../environments/environment'

const contentType = 'application/json;charset=UTF-8'

const getAccessToken = () => {
  if (typeof window !== 'undefined' && typeof localStorage !== 'undefined') {
    return localStorage.getItem('accessToken') || ''
  }
  return ''
}

const handleUnauthorized = () => {
  if (typeof window !== 'undefined') {
    if (typeof localStorage !== 'undefined') {
      localStorage.removeItem('accessToken')
    }
    if (window.location.pathname !== '/login') {
      window.location.href = '/login'
    }
  }
}

async function requestWithAuth(method: 'GET' | 'POST' | 'PUT' | 'DELETE', url: string, data?: any) {
  const requestHeaders = new Headers()
  requestHeaders.append('Content-Type', contentType)

  const accessToken = getAccessToken()
  if (accessToken) {
    requestHeaders.append('Authorization', accessToken)
  }

  const finalUrl = `${environment.apiUrl}${url}`
  const options: RequestInit = {
    method,
    headers: requestHeaders,
    ...(data !== undefined ? { body: JSON.stringify(data) } : {}),
  }

  const rawResponse = await fetch(finalUrl, options)

  if (rawResponse.status === 401) {
    handleUnauthorized()
    try {
      return await rawResponse.json()
    } catch {
      return { error: 'Unauthorized', statusCode: 401 }
    }
  }

  if (rawResponse.status === 204) {
    return null
  }

  try {
    return await rawResponse.json()
  } catch {
    return {
      error: rawResponse.statusText || 'Invalid server response',
      statusCode: rawResponse.status,
    }
  }
}

export const postApiWithAuth = (url: string, data: any) => requestWithAuth('POST', url, data)
export const getApiWithAuth = (url: string) => requestWithAuth('GET', url)
export const deleteApiWithAuth = (url: string) => requestWithAuth('DELETE', url)
export const putApiWithAuth = (url: string, data: any) => requestWithAuth('PUT', url, data)
