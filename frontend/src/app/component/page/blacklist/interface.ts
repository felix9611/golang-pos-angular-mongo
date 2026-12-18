export interface BlacklistForm {
    _id: string,
    ipAddress: string,
    userAgent: string
    reason: string
    asn: string
    networkProvider: string
    evidenceRef: string
    location: string
    remark: string
}