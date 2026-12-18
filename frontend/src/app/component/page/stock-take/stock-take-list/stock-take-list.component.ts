import { Component, OnInit } from '@angular/core'
import { CommonModule } from '@angular/common'
import { RouterLink, RouterLinkActive, RouterOutlet, Router } from '@angular/router'
import { FormsModule } from '@angular/forms'
import { deleteApiWithAuth, getApiWithAuth, postApiWithAuth } from '../../../../../tool/httpRequest-auth'
import { NzTableModule } from 'ng-zorro-antd/table'
import { NzButtonModule } from 'ng-zorro-antd/button'
import { NzModalModule, NzModalService } from 'ng-zorro-antd/modal'
import { NzInputModule } from 'ng-zorro-antd/input'
import { NzFormModule } from 'ng-zorro-antd/form'
import moment from 'moment'
// import { RoleForm } from './interface'
import { NzMessageService } from 'ng-zorro-antd/message'
import { NzPaginationModule } from 'ng-zorro-antd/pagination'
import { NzCheckboxModule } from 'ng-zorro-antd/checkbox'
import { NzSelectModule } from 'ng-zorro-antd/select'
import { StockTakeForm } from './interface'
import { findMenuItem } from '../../../tool-function'
import { UserStoreService } from '../../../../../state/user.service'
import { Subscription } from 'rxjs'
import { FilterListApi, ListOption } from '../../../components/filter-list/filter-list.component'
import { FilterListApiSmall } from '../../../components/filter-list-small/filter-list.component'

@Component({
    standalone: true,
    imports: [
        NzSelectModule, 
        NzCheckboxModule, 
        CommonModule, 
        NzFormModule, 
        NzButtonModule, 
        FormsModule, 
        NzModalModule, 
        NzTableModule, 
        NzInputModule, 
        NzPaginationModule, 
        FormsModule,
        FilterListApiSmall,
        FilterListApi
    ],
    templateUrl: './stock-take-list.component.html',
    styleUrl: './stock-take-list.component.css',
})
export class StockTakeListComponent implements OnInit {
    private rightSubscription: Subscription
    private userRightSubscription: Subscription
    constructor(
        private message: NzMessageService,
        private routeTo: Router,
        private userStoreService: UserStoreService
    ) {

        this.rightSubscription = this.userStoreService.menuRole$.subscribe((data: any) => {
            const answer = findMenuItem(data, 'Stock Take', 'stock-take-list')
            this.userRightInside = {
                read: answer?.read ?? false,
                write: answer.write ?? false,
                update: answer.update ?? false,
                delete: answer.delete ?? false,
                upload: answer.upload ?? false
                 // keep default value
            }
        })

        this.userRightSubscription = this.userStoreService.user$.subscribe((data: any) => {
            this.superAdmin = data.superAdmin
            if (!(data.superAdmin || data.manager)) {
                this.searchForm.placeIds = data.placeIds
            }
        })
    }

    ngOnDestroy() {
        if (this.userStoreService.menuRole$) {
            this.rightSubscription.unsubscribe()
        }
        if (this.userStoreService.user$) {
            this.userRightSubscription.unsubscribe()
        }
    }

    ngOnInit(): void {
        this.loadStockTakeLists()
    }

    userRightInside: any = {
        read: false,
        write: false,
        update: false,
        delete: false
    }

    superAdmin: boolean = false

    dataLists: any[] = []
    totals: number = 0
    handleId: string = ''
    finishDialogVisible: boolean = false
    cancelDialogVisible: boolean = false

    editForm: StockTakeForm = {
        actionName: '',
        actionPlaceId: '',
        remark: '',
    }

    searchForm: any = {
        page: 1,
        limit: 10,
        placeIds: []
    }
    formDialog: boolean = false

    showDialog() {
        this.formDialog = true
    }

    closeDialog() {
        this.formDialog = false
    }

    async loadStockTakeLists() {
        const res = await postApiWithAuth('/stock-take/list', this.searchForm)
        this.dataLists = res.lists
        this.totals = res.total
    }

    async submitForm() {
        const res = await postApiWithAuth('/stock-take/create-form', this.editForm)
        if (res.error) {
            this.message.error(res.error)
        } else {
            this.message.success('Save successful!')
            this.closeDialog()
            this.loadStockTakeLists()

            this.editForm = {
                actionName: '',
                actionPlaceId: '',
                remark: ''
            }
        }
    }

    dateFormat(data: string) {
        return data ? moment(new Date(data)).format('DD-MM-YYYY HH:MM') : null
    }

    getToDetail(id: string) {
        this.routeTo.navigate([`/stock-take-form`], { queryParams: { id } })
    }

    openFinishDialog(id: string) {
        this.handleId = id
        this.finishDialogVisible = true
    }

    closeFinishDialog() {
        this.handleId = ''
        this.finishDialogVisible = false
    }

    openCancelDialog(id: string) {
        this.handleId = id
        this.cancelDialogVisible = true
    }

    closeCancelDialog() {
        this.handleId = ''
        this.cancelDialogVisible = false
    }

    async finshForm() {
        const res = await getApiWithAuth(`/stock-take/finish/${this.handleId}`)
        if (res.finished) {
            this.message.success(res.message)
            this.loadStockTakeLists()
            this.closeFinishDialog()
        } else {
            this.message.error(res.errore)
            this.closeFinishDialog()
        }
    }

    async cancelForm() {
        const res = await getApiWithAuth(`/stock-take/void/${this.handleId}`)
        if (res.finished) {
            this.message.success(res.message)
            this.loadStockTakeLists()
            this.closeFinishDialog()
        } else {
            this.message.error(res.error)
            this.closeFinishDialog()
        }
    }
    // Location data
    placeTotal: number = 0
    places: any = []
    placeOptions: ListOption[] = [];
    placeSearchForm: any = {
        placeCode: '',
        placeName: '',
        page: 1,
        limit: 10
    }
    loadPlaceLists = async (
        url: string,
        body: Record<string, unknown>,
    ): Promise<ListOption[]> => {
        const payload = {
          ...this.placeSearchForm,
          ...body,
        }
    
        try {
            const res = await postApiWithAuth(url, payload);
        
            this.places = res ?? [];
            this.placeTotal = res.length ?? 0;
        
            this.placeOptions = this.places.map((a: any) => ({
                value: a.id,
                label: `${a.placeCode} - ${a.placeName}`,
            }))
    
            return this.placeOptions
        } catch (error) {
            this.message.error('API request failed')
            throw error
        }
    }
}