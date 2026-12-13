import { request } from '@/util/request'

export interface Ad {
    title: string
    subtitle: string
    content: string
    link: string
    logo: string
}

export const getAd = (): Promise<Ad> => request('/api/ad')
