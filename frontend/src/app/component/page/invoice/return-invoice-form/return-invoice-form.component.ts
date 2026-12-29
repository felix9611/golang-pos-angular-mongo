import { CommonModule } from '@angular/common'
import { Component, DestroyRef, inject, OnInit } from '@angular/core'
import { FormsModule } from '@angular/forms'
import { MatIconModule } from '@angular/material/icon'
import { NzDatePickerModule } from 'ng-zorro-antd/date-picker'
import { NzFormModule } from 'ng-zorro-antd/form'
import { NzInputModule } from 'ng-zorro-antd/input'
import { NzInputNumberModule } from 'ng-zorro-antd/input-number'
import { NzSelectModule } from 'ng-zorro-antd/select'
import { NzTableModule } from 'ng-zorro-antd/table'
import { UpdateReturnInvoiceDto } from './interface'
import { getApiWithAuth, postApiWithAuth } from '../../../../../tool/httpRequest-auth'
import { NzCheckboxModule } from 'ng-zorro-antd/checkbox'
import { ActivatedRoute, Router } from '@angular/router'
import { NzMessageService } from 'ng-zorro-antd/message'
import { UserStoreService } from '../../../../../state/user.service'
import { debounceTime, Subscription, timer } from 'rxjs'
import { findMenuItem } from '../../../tool-function'
import { FilterListApiSmall, ListOption } from '../../../components/filter-list-small/filter-list.component'
import { takeUntilDestroyed } from '@angular/core/rxjs-interop'

@Component({
    imports: [
            CommonModule,
            FormsModule,
            NzFormModule,
            NzSelectModule,
            NzInputModule,
            NzInputNumberModule,
            NzTableModule,
            MatIconModule,
            NzDatePickerModule,
            NzCheckboxModule,
            FilterListApiSmall 
        ],
        templateUrl: './return-invoice-form.component.html'
})
export class ReturnInvoiceFormComponent implements OnInit {
    private destroyRef = inject(DestroyRef)
    private rightSubscription: Subscription
    constructor(
            private route: ActivatedRoute, 
            private routeTo: Router,
            private message: NzMessageService,
            private userStoreService: UserStoreService
    ) {
         this.rightSubscription = this.userStoreService.menuRole$.subscribe((data: any) => {
            const answer = findMenuItem(data, 'Create Return', 'create-return-invoice')
            this.userRightInside = {
                read: answer?.read ?? false,
                write: answer?.write ?? false,
                update: answer?.update ?? false,
                delete: answer?.delete ?? false,
                upload: answer?.upload ?? false
                     // keep default value
                }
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
        update: false
    }

    ngOnInit(): void {}

    returnInvoiceForm: UpdateReturnInvoiceDto = {
        returnInvoiceNo: '',
        returnReason: '',
        returnLocationId: '',
        returnDatail: '',
        returnMethod: '',
        processMethod: '',
        refund: false,
        refundAmount: 0,
        refundMethod: '',
        returnToVendor: false,
        returnItems: [],

        _id: ''
    }

    itemSubmitForm: any = {
        productCode: '',
        productId: '',
        qty: 0,
        price: 0,
        taxType: '',
        taxCode: '',
        taxRate: 0,
        taxAmount: 0,
        product: {}
    }

    maxQty: number = 0
    oldQtys: number = 0

    invoiceDetail: any = {}

    goBackList() {
        this.routeTo.navigate(['invoice-list'])
    }

    async returnInvoiceNoChanged(event: any) {
        const trimmed = String(event ?? '').trim()
        if (!trimmed) {
            this.invoiceDetail = {}
            return
        }
        const data = await getApiWithAuth(`/invoice/number/${encodeURIComponent(trimmed)}`)
        if (data?._id) {
            this.invoiceDetail = data
                if (!this.returnInvoiceForm.returnLocationId) {
                    this.returnInvoiceForm.returnLocationId = data.locationId || ''
            }
        }
    }

    searchInvoiceItem() {
        const data = this.invoiceDetail?.invoiceItems?.find((x: any) => x.product?.productCode === this.itemSubmitForm.productCode)

        if (data?._id) {
            this.itemSubmitForm.productId = data.product._id
            this.itemSubmitForm.product = data.product   
            this.itemSubmitForm.price = data.price
            this.itemSubmitForm.taxRate = data.taxRate      
            this.itemSubmitForm.taxAmount = data.taxAmount
            this.itemSubmitForm.taxType = data.taxType
            this.itemSubmitForm.taxCode = data.taxCode
            this.itemSubmitForm.qty = data.qty  
            this.oldQtys = data.qty
            this.maxQty = data.qty
        }
    }

    qtyChanged(event: any) {
        const qty = Math.max(0, Math.min(Number(event) || 0, this.maxQty))
        const origin = this.invoiceDetail?.invoiceItems?.find(
            (x: any) => x.product?._id === this.itemSubmitForm.productId
        )
        const unitPrice = origin?.qty ? Number(origin.price) / Number(origin.qty) : 0
        const price = Number((qty * unitPrice).toFixed(2))
        const taxRate = Number(this.itemSubmitForm.taxRate) || 0
        this.itemSubmitForm.qty = qty
        this.itemSubmitForm.price = price
        this.itemSubmitForm.taxAmount = Number((price * (1 + taxRate)).toFixed(2))
    }

    addToList() {
        const { productId, productCode, qty, price, taxRate, taxCode, taxType, taxAmount, product } = this.itemSubmitForm
        if (productId && productCode && Number(qty) > 0 && Number(qty) <= this.maxQty) {
            const addToListItem = {
                productId,
                productCode,
                qty,
                price,
                taxRate,
                taxCode, 
                taxType,
                taxAmount,
                product,
                returnInvoiceId: this.invoiceDetail._id // Assuming returnInvoiceId is the _id of the Invoice DETAIL
            }

            if (qty > 0 && qty <= this.maxQty) {
                this.returnInvoiceForm.refundAmount = Number((Number(this.returnInvoiceForm.refundAmount) + Number(this.itemSubmitForm.price)).toFixed(2))
            }
            
            this.returnInvoiceForm.returnItems.push(addToListItem)
            this.itemSubmitForm = {}
        } else {
            this.message.error('The product may not correct! Please contact admin!')
        }
        
    }

    removeItem(index: number) {
        this.returnInvoiceForm.refundAmount = Number((Number(this.returnInvoiceForm.refundAmount) - Number(this.returnInvoiceForm.returnItems[index].price)).toFixed(2))
        this.returnInvoiceForm.returnItems.splice(index, 1)
    }


    async submitForm() {
        if (!this.returnInvoiceForm.returnItems.length) { 
            this.message.error('Please add return items!')
            return 
        }
        if (!this.returnInvoiceForm.returnLocationId) {
            this.returnInvoiceForm.returnLocationId = this.invoiceDetail.locationId
        }
        const data = await postApiWithAuth('/return-invoice/create', this.returnInvoiceForm)
        if (data?._id) {
            this.returnInvoiceForm = {
                returnInvoiceNo: '',
                returnReason: '',
                returnLocationId: '',
                returnDatail: '',
                returnMethod: '',
                processMethod: '',
                refund: false,
                refundAmount: 0,
                refundMethod: '',
                returnToVendor: false,
                returnItems: [],
        
                _id: ''
            }

            this.message.info('Data save successfully!')

            timer(2500).pipe(takeUntilDestroyed(this.destroyRef)).subscribe(() => {
                this.routeTo.navigate([`/return-invoice-detail`], { queryParams: { id: data._id } })
            })
        } else {
            this.message.error(data?.error || data?.message || 'Save failed')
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
                value: a._id,
                label: `${a.placeCode} - ${a.placeName}`,
            }))
    
            return this.placeOptions
        } catch (error) {
            this.message.error('API request failed')
            throw error
        }
    }
}
