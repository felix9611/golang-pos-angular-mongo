import { inject, Injectable } from '@angular/core'
import { BehaviorSubject } from 'rxjs'
import { UserInfo } from './interface'
import { Router } from '@angular/router'
import { LocalStorageService } from './localStorage.service'
import { getApiWithAuth, postApiWithAuth } from '../tool/httpRequest-auth'

@Injectable({
  providedIn: 'root'
})
export class UserStoreService {
    constructor(
        private localStorageService: LocalStorageService
    ) {}

    router = inject(Router)
    private accessToken: string = ''
    private initialState: UserInfo = { 
        _id: '',
        username: '',
        accessToken: '',
        avatarBase64: '',
        roles: [],
        roleLists: [],
        email: '',
        loginRecords: [],
        placeIds: [],
        locations: [],
        deptIds: [],
        department: [],
    }
    private userMenu: any[] = []
    private userMenuRole: any[] = []
    private tokenSubject = new BehaviorSubject<string>(this.accessToken)
    private userSubject = new BehaviorSubject<UserInfo>(this.initialState)
    private menuSubject = new BehaviorSubject<any[]>(this.userMenu)
    private menuRoleSubject = new BehaviorSubject<any[]>(this.userMenuRole)
    user$ = this.userSubject.asObservable()
    token$ = this.tokenSubject.asObservable()
    menu$ = this.menuSubject.asObservable()
    menuRole$ = this.menuRoleSubject.asObservable()

    get user(): UserInfo {
        return this.userSubject.value
    }

    get token(): string {
        return this.tokenSubject.value
    }

    async isAuthenticated(): Promise<boolean> {
        const token = this.getAccessToken()
        if (!token) return false
        return await this.verifyToken()
    }

    setAccessToken(token: string): void {
        this.tokenSubject.next(`Bearer ${token}`)
        this.localStorageService.setItem('accessToken', `Bearer ${token}`)
    }

    getAccessToken() {
        return this.localStorageService.getItem('accessToken')
    }

    setUser(info: UserInfo): void {
        this.userSubject.next(info)
    }

    setMenu(menu: any[]): void {
        this.menuSubject.next(menu)
    }

    setMenuRole(menuRole: any[]): void {
        this.menuRoleSubject.next(menuRole)
    }
    

    logout(): void {
        this.userSubject.next({ 
            _id: '',
            username: '',
            accessToken: '',
            avatarBase64: '',
            roles: [],
            roleLists: [],
            email: '',
            loginRecords: [],
            placeIds: [],
            locations: [],
            deptIds: [],
            department: [],

        })
        this.menuSubject.next([])
        this.menuRoleSubject.next([])
        this.localStorageService.removeItem('accessToken')
        this.tokenSubject.next('')
        this.toLoginPage()
    }

    toLoginPage() {
        this.router.navigate(['/login'])
    }

    async loadUserInfo() {
        try {
            const data = await getApiWithAuth('/auth/user-profile')
            if (data && !data.error && data._id) {
                this.setUser(data)
            }
        } catch {
            this.setUser(this.initialState)
        }
    }

    async verifyToken(): Promise<boolean> {
        try {
            const result: { username?: string } = await getApiWithAuth('/auth/verify-token')
            return typeof result?.username === 'string' && result.username.length > 0
        } catch {
            return false
        }
    }

    async loadMenus() {
        const user = this.user
        if (!user?.roleLists?.length) {
            this.setMenu([])
            return
        }
        const menuIds = Array.from(
            new Set(user.roleLists.flatMap((role: any) => role.menuIds ?? []))
        )
        if (menuIds.length === 0) {
            this.setMenu([])
            return
        }
        try {
            const data = await postApiWithAuth('/sys/menu/user/tree-menu', { ids: menuIds })
            this.setMenu(Array.isArray(data) ? data : [])
        } catch {
            this.setMenu([])
        }
    }

    async loadMenuRoles() {
        const user = this.user
        if (!user?.roles?.length) {
            this.setMenuRole([])
            return
        }
        try {
            const data = await postApiWithAuth('/sys/role/list-permission', { roleIds: user.roles })
            this.setMenuRole(Array.isArray(data) ? data : [])
        } catch {
            this.setMenuRole([])
        }
    }
}