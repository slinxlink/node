import router from '@/router'

export const request = async (url: string, options: RequestInit = {}) => {
    const token = localStorage.getItem('token')

    const res = await fetch(url, {
        ...options,
        headers: {
            'Content-Type': 'application/json',
            ...(token ? { Authorization: `Bearer ${token}` } : {}),
            ...options.headers,
        },
    })

    // 会话过期：跳登录，请求永远挂起，不把空数据交给页面
    if (res.status === 401 && !url.includes('/auth/login')) {
        if (localStorage.getItem('token')) {
            localStorage.removeItem('token')
            router.push('/login')
        }
        return new Promise(() => {})
    }

    if (!res.ok) {
        const data = await res.json()
        throw data
    }

    return res.json()
}
