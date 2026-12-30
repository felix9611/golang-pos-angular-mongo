import { Component } from '@angular/core'
import { CommonModule } from '@angular/common'
import { FormsModule } from '@angular/forms'
import { getApiWithAuth, postApiWithAuth } from '../../../../tool/httpRequest-auth'
import { NzTableModule } from 'ng-zorro-antd/table'
import { NzButtonModule } from 'ng-zorro-antd/button'
import { NzModalModule, NzModalService } from 'ng-zorro-antd/modal'
import { NzInputModule } from 'ng-zorro-antd/input'
import { NzFormModule } from 'ng-zorro-antd/form'
import moment from 'moment'
import { CodeTypeForm } from './interface'
import { NzMessageService } from 'ng-zorro-antd/message'
import { NzPaginationModule } from 'ng-zorro-antd/pagination'
import { findMenuItem } from '../../tool-function'
import { UserStoreService } from '../../../../state/user.service'
import { Subscription } from 'rxjs'
import { formatJson, readExcelFile } from '../../../../tool/excel-helper'
import { NzUploadModule } from 'ng-zorro-antd/upload'
import { DownloadExcelTemplateComponent } from '../../components/download-template-component/download-template-component.component'
import { UploadDialogComponent } from '../../components/upload-dialog-component/upload-dialog-component.component'
import { DownloadExcelDataComponent } from '../../components/download-excel-component/download-excel-data-component.component'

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
        DownloadExcelTemplateComponent,
        UploadDialogComponent,
        DownloadExcelDataComponent
    ],
    templateUrl: './code-type.component.html',
    styleUrl: './code-type.component.css',
})
export class CodeTypeComponent {
    private rightSubscription: Subscription
    
    constructor(
        private message: NzMessageService,
        private userStoreService: UserStoreService
    ) {
        this.rightSubscription = this.userStoreService.menuRole$.subscribe((data: any) => {
            const answer = findMenuItem(data, 'Code Type', 'code-type')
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

    editForm: CodeTypeForm = {
        _id: '',
        valueCode: '',
        valueName: '',
        type: ''
    }

    okText: string = 'Create'

    dataLists: any[] = []
    totals: number = 0
    editFormDialog: boolean = false
    removeDialog: boolean = false
    handleRemoveId: string = ''

    ngOnInit() {
        this.loadCodeTypeLists()
    }

    async submitForm() {
        const url = this.editForm._id === '' ? '/base/code-type/create' : `/base/code-type/update`

        const res = await postApiWithAuth(url, this.editForm)

        if (res.error) {
            this.message.error(res.error)
        } else if (res.matchedCount === 1 || !res.error) {
            this.message.success('Save successful!')
            this.closeDialog()
            this.loadCodeTypeLists()
        }
    }

    async loadCodeTypeLists() {
        const res = await postApiWithAuth('/base/code-type/list', this.searchForm)
        this.dataLists = res.lists
        this.totals = res.total
    }

    showDialog() {
        this.editFormDialog = true
    }

    closeDialog() {
        this.editForm = {
            _id: '',
            valueCode: '',
            valueName: '',
            type: ''
        }

        this.okText = 'Create'
        this.editFormDialog = false
    }

    handleRomeve(id: string) {
        this.handleRemoveId = id
        this.removeDialog = true
    }

    closeRemoveDialog() {
        this.removeDialog = false
    }

    async handleRemove() {
        const url = `/base/code-type/remove/${this.handleRemoveId}`

        const res: any = await getApiWithAuth(url)

        if (res.message) {
            this.message.info(res.message)
            this.loadCodeTypeLists()
            this.closeRemoveDialog()
        } else {
            this.message.error(res.error)
        }
    }


    dateFormat(data: string) {
        return data ? moment(new Date(data)).format('DD-MM-YYYY HH:mm') : null
    }

    async getOneData(id:string) {
        const res = await getApiWithAuth(`/base/code-type/one/${id}`)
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