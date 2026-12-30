import { Component, DestroyRef, inject, OnInit } from '@angular/core'
import { CommonModule } from '@angular/common'
import { UserStoreService } from '../../../../state/user.service'
import { NzFormModule } from 'ng-zorro-antd/form'
import { NzInputModule } from 'ng-zorro-antd/input'
import { FormsModule } from '@angular/forms'
import { NzModalModule } from 'ng-zorro-antd/modal'
import { NzMessageService } from 'ng-zorro-antd/message'
import { postApiWithAuth } from '../../../../tool/httpRequest-auth'
import { NzIconModule } from 'ng-zorro-antd/icon'
import { NzUploadFile, NzUploadModule } from 'ng-zorro-antd/upload'
import { Observable, Observer } from 'rxjs'
import { uploadImgToBase64 } from '../../../../tool/imageUpload'
import { NzTableModule } from 'ng-zorro-antd/table'
import { takeUntilDestroyed } from '@angular/core/rxjs-interop'
import moment from 'moment'

@Component({
    // selector: 'app-footer',
    imports: [CommonModule, NzFormModule, NzInputModule, FormsModule, NzModalModule, NzIconModule, NzUploadModule, NzTableModule],
    templateUrl: './user-info.component.html',
    styleUrl: './user-info.component.css',
})
export class UserInfoComponent implements OnInit {
    private destroyRef = inject(DestroyRef)
    constructor(private userService: UserStoreService, private message: NzMessageService) {}

    userInfo: any = { 
        _id: '',
        username: '',
        accessToken: '',
        avatarBase64: '',
        deptId: 0,
        roleIds: [],
        roleLists: [],
        email: '', 
        loginRecords: []
    }

    resetPwForm: any = {
        newPassword: '',
        againNewPassword: ''
    }

    passwordVisible = false

    resetPwDialog: boolean = false

    ngOnInit() {
        this.userService.user$
            .pipe(takeUntilDestroyed(this.destroyRef))
            .subscribe(user => {
                this.userInfo = user
        })
    }  

    openResetPWDialog() {
        this.resetPwDialog = true
    }

    closeResetPWDialog() {
        this.resetPwDialog = false
    }

    async submitForm() {
        
        const newPassword = typeof this.resetPwForm.newPassword === 'string' ? this.resetPwForm.newPassword : ''
        const againNewPassword = typeof this.resetPwForm.againNewPassword === 'string' ? this.resetPwForm.againNewPassword : ''
        
        if (newPassword.length < 8) {
            this.message.error('Password must length 8 digits or over!')
        } else if (newPassword !== againNewPassword) {
            this.message.error('Two passwords are inconsistent!')    
        } else {
            const res = await postApiWithAuth('/sys/user/user-self/update-password', {  password: newPassword })

            if (res?.renew === true) {
                this.message.info(res.message)
                this.closeResetPWDialog()
            } else {
                this.message.error(res?.error || res?.message || 'Update failed')
            }  
        }
    }
    // upload

    loading = false
    avatarUrl?: string = ''
    previewImage: string = ''

    beforeUpload = (file: NzUploadFile, _fileList: NzUploadFile[]): Observable<boolean> =>
        new Observable((observer: Observer<boolean>) => {
          const isJpgOrPng = file.type === 'image/jpeg' || file.type === 'image/png'
          if (!isJpgOrPng) {
            this.message.error('You can only upload JPG or PNGfile!')
            observer.complete()
            return
          }
          const isLt2M = file.size! / 1024 / 1024 < 3
          if (!isLt2M) {
            this.message.error('Image must smaller than 3MB!')
            observer.complete()
            return
          }

          observer.next(isJpgOrPng && isLt2M)
          observer.complete()
    })
    

    async handleChange(info: { file: any }) {
        const response: any = await uploadImgToBase64(info.file.originFileObj)
        this.avatarUrl = response.data
    }


    async handleUpdateAvatar() {
        const response = await postApiWithAuth('/sys/user/user-self/update-avatar', { photo: this.avatarUrl})

        if (response.matchedCount) {
            this.message.success('Update success!')
            this.userService.loadUserInfo()
            this.avatarUrl = ''
        } else {
            this.message.error('Ooops! Try again!')
        }
    }

    dateFormat(data: string) {
        return data ? moment(data).format('DD-MM-YYYY HH:mm') : null
    }
}