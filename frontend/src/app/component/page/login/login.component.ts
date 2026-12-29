import { Component, OnInit } from '@angular/core'
import { CommonModule } from '@angular/common'
import { Router } from '@angular/router'
import { FormsModule } from '@angular/forms'
import { UserStoreService } from '../../../../state/user.service'
import { getApiFromOutside, postApi } from '../../../../tool/httpRequest-public'
import { NzMessageService } from 'ng-zorro-antd/message'

@Component({
    // selector: 'app-footer',
    standalone: true,
    imports: [CommonModule, FormsModule],
    templateUrl: './login.component.html',
    styleUrl: './login.component.scss',
})
export class LoginComponent implements OnInit{
    constructor(
        private userStoreService: UserStoreService, 
        private router: Router,
        private message: NzMessageService
    ) {}
    ngOnInit(): void {
        this.getIpAdress()
    }

    loginForm: any = {
        username: '',
        password: '',
        ipAddress: ''
    }

    standalone = {
        standalone: true
    }

    async login() {
        const res = await postApi('/auth/login', this.loginForm)
        if (res?.accessToken) {
            this.userStoreService.setAccessToken(res.accessToken)
            const checkpoint = await this.userStoreService.isAuthenticated()
            if (checkpoint) {
                await this.userStoreService.loadUserInfo()
                const user: any = this.userStoreService.user
                if (user?.superAdmin || user?.manager) {
                    this.router.navigate(['/tasks'])
                } else {
                    this.router.navigate(['/sale-point'])
                }
            }
        } else {
            this.message.error(res?.message || res?.error || 'Login failed')
        }
    }

    cleanForm() {
        this.loginForm.username = ''
        this.loginForm.password = ''
    }

    async getIpAdress() {
        const res = await getApiFromOutside('https://geolocation-db.com/json/')
        this.loginForm.ipAddress = res.IPv4
    }
}