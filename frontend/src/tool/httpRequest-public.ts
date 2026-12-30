import { environment } from "../environments/environment"


const contentType = 'application/json;charset=UTF-8'

async function request(method: 'GET' | 'POST' | 'PUT' | 'DELETE', url: string, data?: any) {
  const requestHeaders = new Headers()
  requestHeaders.append('Content-Type', contentType)

  const finalUrl = `${environment.apiUrl}${url}`
  const options: RequestInit = {
    method,
    headers: requestHeaders,
    ...(data !== undefined ? { body: JSON.stringify(data) } : {}),
  }

  const rawResponse = await fetch(finalUrl, options)

  if (rawResponse.status === 401) {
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

export async function apiFromOutside(method: 'GET' | 'POST' | 'PUT' | 'DELETE', url: string, data?: any) {
  const requestHeaders = new Headers()
  requestHeaders.append('Content-Type', contentType)

  const options: RequestInit = {
    method,
    headers: requestHeaders,
    ...(data !== undefined ? { body: JSON.stringify(data) } : {}),
  }

  const rawResponse = await fetch(url, options)

  if (rawResponse.status === 401) {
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

export const getApiFromOutside = async (url: string, headers?: any) => {
    const rawResponse = await fetch(url, {
        method: 'GET'
    })

    if (rawResponse.status === 401) {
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

export const postApi = (url: string, data: any) => request('POST', url, data)
export const getApi = (url: string) => request('GET', url)
export const deleteApi = (url: string) => request('DELETE', url)
export const putApi = (url: string, data: any) => request('PUT', url, data)