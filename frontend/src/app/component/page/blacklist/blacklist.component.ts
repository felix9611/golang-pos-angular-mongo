import { Component } from '@angular/core'
import { CommonModule } from '@angular/common'
import { FormsModule } from '@angular/forms'
import { deleteApiWithAuth, getApiWithAuth, postApiWithAuth } from '../../../../tool/httpRequest-auth'
import { NzTableModule } from 'ng-zorro-antd/table'
import { NzButtonModule } from 'ng-zorro-antd/button'
import { NzModalModule, NzModalService } from 'ng-zorro-antd/modal'
import { NzInputModule } from 'ng-zorro-antd/input'
import { NzFormModule } from 'ng-zorro-antd/form'
import moment from 'moment'
import { BlacklistForm } from './interface'
import { NzMessageService } from 'ng-zorro-antd/message'
import { NzPaginationModule } from 'ng-zorro-antd/pagination'
import { findMenuItem } from '../../tool-function'
import { UserStoreService } from '../../../../state/user.service'
import { Subscription } from 'rxjs'
import { NzUploadModule } from 'ng-zorro-antd/upload'
//import { DownloadExcelTemplateComponent } from '../../components/download-template-component/download-template-component.component'
//import { UploadDialogComponent } from '../../components/upload-dialog-component/upload-dialog-component.component'
//import { DownloadExcelDataComponent } from '../../components/download-excel-component/download-excel-data-component.component'

@Component({
    // selector: 'app-footer',
    standalone: true,
    imports: [
        CommonModule, 
        NzFormModule, 
        NzButtonModule, 
        FormsModule, 
        NzModalModule, 
        NzTableModule, 
        NzInputModule, 
        NzPaginationModule, 
        NzUploadModule,
      //  DownloadExcelTemplateComponent,
     //   UploadDialogComponent,
     //   DownloadExcelDataComponent
    ],
    templateUrl: './blacklist.component.html',
    styleUrl: './blacklist.component.css',
})
export class BlacklistComponent {
    private rightSubscription: Subscription
    
    constructor(
        private message: NzMessageService,
        private userStoreService: UserStoreService
    ) {
        this.rightSubscription = this.userStoreService.menuRole$.subscribe((data: any) => {
            const answer = findMenuItem(data, 'Blacklist', 'blacklist')
            this.userRightInside = {
                read: answer?.read ?? false,
                write: answer?.write ?? false,
                update: answer?.update ?? false,
                delete: answer?.delete ?? false,
                upload: answer?.upload ?? false
                 // keep default value
            }
            this.excelFileSetting.code = answer?.excelFunctionCode ?? ''
            this.preLoadExcelSetting()
        })
    }

    ngOnDestroy() {
        if (this.userStoreService.menuRole$) {
            this.rightSubscription.unsubscribe()
        }
    }

    userRightInside: any = {
        read: false,
        write: false,
        update: false,
        delete: false
    }

    searchForm: any = {
        page: 1,
        limit: 10
    }

    editForm: BlacklistForm  = {
        _id: '',
        ipAddress: '',
        userAgent: '',
        reason: '',
        asn: '',
        networkProvider: '',
        evidenceRef: '',
        location: '',
        remark: '',
    }

    okText: string = 'Create'

    dataLists: any[] = []
    totals: number = 0
    editFormDialog: boolean = false
    removeDialog: boolean = false
    handleRemoveId: string = ''

    ngOnInit() {
        this.loadBlacklistLists()
    }

    async submitForm() {
        const url = this.editForm._id !== '' ? '/base/blacklist/update': '/base/blacklist/create'

        const res = await postApiWithAuth(url, this.editForm)

        if (res.error) {
            this.message.error(res.error)
        } else if (res.matchedCount === 1 || !res.error) {
            this.message.success('Save successful!')
            this.closeDialog()
            this.loadBlacklistLists()
        }
    }

    async loadBlacklistLists() {
        const res = await postApiWithAuth('/base/blacklist/list', this.searchForm)
        this.dataLists = res.lists
        this.totals = res.total
    }

    showDialog() {
        this.editFormDialog = true
    }

    closeDialog() {
        this.editFormDialog = false
        this.okText = 'Create'
        this.editForm = {
            _id: '',
            ipAddress: '',
            userAgent: '',
            reason: '',
            asn: '',
            networkProvider: '',
            evidenceRef: '',
            location: '',
            remark: '',
        }
    }

    handleRomeve(id: string) {
        this.handleRemoveId = id
        this.removeDialog = true
    }

    closeRemoveDialog() {
        this.removeDialog = false
    }

    async handleRemove() {
        const url = `/base/blacklist/remove/${this.handleRemoveId}`

        const res: any = await deleteApiWithAuth(url)

        if (res.acknowledged) {
            this.message.info('Remove success')
            this.loadBlacklistLists()
            this.closeRemoveDialog()
        } else {
            this.message.error(res.error)
        }
    }


    dateFormat(data: string) {
        return data ? moment(data).format('DD-MM-YYYY HH:mm') : null
    }

    async getOneData(id:string) {
        const res = await getApiWithAuth(`/base/blacklist/one/${id}`)
        if (res.error) {
            this.message.error(res.error)
        } else if (!res.error) {
            this.editForm = res
            this.okText = 'Update'
            this.showDialog()
        }
    }

    excelFileSetting: any = {
        code: ''
    }

    dbFieldList: string[] = []
    excelFieldList: string[] = []
    async preLoadExcelSetting() {
        const res = await getApiWithAuth(`/sys/excel-field-match/code/${this.excelFileSetting.code}`)
        this.dbFieldList = res.fieldLists.map((item: any) => item.dbFieldName)
        this.excelFieldList = res.fieldLists.map((item: any) => item.excelFieldName)
    }
}