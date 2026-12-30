import { Component, OnInit, DestroyRef, inject } from '@angular/core'
import { getApiWithAuth, postApiWithAuth } from '../../../../tool/httpRequest-auth'
import { NzFormModule } from 'ng-zorro-antd/form'
import { FormsModule } from '@angular/forms'
import { CommonModule } from '@angular/common'
import { NzSelectModule } from 'ng-zorro-antd/select'
import { NzInputModule } from 'ng-zorro-antd/input'
import { NzInputNumberModule } from 'ng-zorro-antd/input-number'
import { NzTableModule } from 'ng-zorro-antd/table'
import { CreateInvoiceForm, InvoicePaymentDto, MmeberForm, ProductFormDto } from './interface'
import { NzButtonModule } from 'ng-zorro-antd/button'
import { MatButtonModule } from '@angular/material/button'
import { NzModalModule } from 'ng-zorro-antd/modal'
import { NzMessageService } from 'ng-zorro-antd/message'
import { Subject, debounceTime, timer } from 'rxjs'
import { Router } from '@angular/router'
import { UserStoreService } from '../../../../state/user.service'
import { FilterListApiSmall, ListOption } from '../../components/filter-list-small/filter-list.component'
import { takeUntilDestroyed } from '@angular/core/rxjs-interop'

@Component({
    templateUrl: './sale-point.component.html',
    imports: [
        NzFormModule,
        FormsModule,
        CommonModule,
        NzSelectModule,
        NzInputModule,
        NzInputNumberModule,
        NzTableModule,
        NzButtonModule,
        MatButtonModule,
        NzModalModule,
        FilterListApiSmall
    ]
})
export class SalePointComponent implements OnInit {
    private destroyRef = inject(DestroyRef)
    private productCode$ = new Subject<string>()

    constructor(
        private routeTo: Router,
        private message: NzMessageService,
        private userStoreService: UserStoreService,
    ) {
        this.userStoreService.user$
            .pipe(takeUntilDestroyed(this.destroyRef))
            .subscribe((data: any) => {
                this.superAdmin = !!data?.superAdmin
                if (!(data?.superAdmin || data?.manager)) {
                    if (data?.locations?.length === 1) {
                        const loc = data.locations[0]
                        this.invoiceForm.locationId = loc._id
                        this.invoiceForm.locationCode = loc.country || ''
                        this.taxInfoFilter.countryCode = loc.country || ''
                    }
                }
            })

        this.productCode$
            .pipe(debounceTime(300), takeUntilDestroyed(this.destroyRef))
            .subscribe((code) => {
                this.fetchProductByCode(code)
            })
    }

    ngOnInit(): void {
        this.orgTotal = 0
        this.orgTotalAfterTax = 0
    }

    superAdmin: boolean = false
    isSubmitting: boolean = false

    invoiceForm: CreateInvoiceForm = {
        memberId: '',
        locationId: '',
        locationCode: '',
        totalAmount: 0,
        discount: 0,
        discountType: '',
        taxTotal: 0,
        remark: '',
        invoiceItems: [],
        invoicePayments: []
    }

    enterProductForm: any = {
        productCode: '',
        productId: '',
        productName: '',
        locationId: '',
        qty: 0,
        retailPrice: 0,
        discount: 0,
        discountType: '',
        allTotalPrice: 0,
        taxRate: 0,
        taxRateDisplay: 0,
        taxAmount: 0,
        taxType: '',
        taxCode: ''
    }

    productForm: ProductFormDto = {
        _id: '',
        productCode: '',
        productName: '',
        itemCode: '',
        brandCode: '',
        brandName: '',
        typeId: '',
        deptId: '',
        vendorId: '',
        unit: '',
        costPrice: 0,
        retailPrice: 0,
        description: '',
        remark: '',
        taxType: ''
    }

    taxInfoFilter = {
        taxType: '',
        countryCode: ''
    }

    memberSearch: string = ''

    discountList = [
        { type: '%' },
        { type: '$' },
    ]

    payMethodCategory: any = [
        { key: 'Cash' },
        { key: 'IC Card' },
        { key: 'Credit Card' },
        { key: 'E-payment' },
    ]

    inputedProductList: any[] = []
    inputedPaymentList: any[] = []

    productCodeChanged(event: string) {
        this.productCode$.next(event || '')
    }

    private async fetchProductByCode(code: string) {
        const trimmed = code.trim()
        if (!trimmed) return

        const data = await getApiWithAuth(`/product/product-list/code/${encodeURIComponent(trimmed)}`)
        if (!data?._id || data.error) return

        this.enterProductForm.productId = data._id
        this.enterProductForm.productName = data.productName || ''
        this.enterProductForm.retailPrice = Number(data.retailPrice) || 0
        this.enterProductForm.qty = 1
        this.productForm = data

        this.taxInfoFilter.taxType = data.taxType || ''
        if (!this.taxInfoFilter.countryCode && this.places.length === 1) {
            this.taxInfoFilter.countryCode = this.places[0]?.country || this.invoiceForm.locationCode || ''
        }

        this.recalculateEnterProduct()

        if (this.taxInfoFilter.taxType && this.taxInfoFilter.countryCode) {
            await this.findTaxInfoForSalePoint()
        }
    }

    locationIdChanged(event: string) {
        if (!event) return
        const data = this.places.find((item: any) => item._id === event)
        if (!data) return

        this.invoiceForm.locationCode = data.country || ''
        this.taxInfoFilter.countryCode = data.country || ''
        if (this.taxInfoFilter.taxType && this.taxInfoFilter.countryCode) {
            this.findTaxInfoForSalePoint()
        }
    }

    recalculateEnterProduct() {
        const qty = Math.max(Number(this.enterProductForm.qty) || 0, 0)
        const retailPrice = Math.max(Number(this.enterProductForm.retailPrice) || 0, 0)
        const discount = Math.max(Number(this.enterProductForm.discount) || 0, 0)
        const taxRate = Number(this.enterProductForm.taxRate) || 0

        let unitAfterDiscount = retailPrice
        if (this.enterProductForm.discountType === '%') {
            unitAfterDiscount = retailPrice * (1 - Math.min(discount, 100) / 100)
        } else if (this.enterProductForm.discountType === '$') {
            unitAfterDiscount = Math.max(retailPrice - discount, 0)
        }

        const totalPrice = Number((unitAfterDiscount * qty).toFixed(2))
        const afterTax = Number((totalPrice * (1 + taxRate)).toFixed(2))

        this.enterProductForm.allTotalPrice = totalPrice
        this.enterProductForm.taxAmount = afterTax
    }

    addToList() {
        const { productId, productCode, qty, allTotalPrice, discount, discountType, taxAmount, taxRate, taxCode, taxType } = this.enterProductForm
        if (!productId) {
            this.message.warning('Please enter a valid product code')
            return
        }
        if (!qty || Number(qty) <= 0) {
            this.message.warning('Quantity must be greater than 0')
            return
        }

        const addToList = {
            productId,
            productCode,
            qty: Number(qty),
            price: Number(allTotalPrice) || 0,
            discount: Number(discount) || 0,
            discountType: discountType || '',
            taxAmount: Number(taxAmount) || 0,
            taxRate: Number(taxRate) || 0,
            taxCode: taxCode || '',
            taxType: taxType || ''
        }

        this.inputedProductList = [...this.inputedProductList, addToList]
        this.recalculateInvoiceTotal()

        this.enterProductForm = {
            productCode: '',
            productId: '',
            productName: '',
            locationId: '',
            qty: 0,
            retailPrice: 0,
            discount: 0,
            discountType: '',
            allTotalPrice: 0,
            taxAmount: 0,
            taxType: '',
            taxCode: '',
            taxRate: 0,
            taxRateDisplay: 0
        }
    }

    orgTotal: number = 0
    orgTotalAfterTax: number = 0

    // RIGHT

    removeItem(index: number) {
        this.inputedProductList = this.inputedProductList.filter((_, i) => i !== index)
        this.recalculateInvoiceTotal()
    }

    recalculateInvoiceTotal() {
        this.orgTotal = Number(
            this.inputedProductList.reduce((sum, item) => sum + Number(item.price || 0), 0).toFixed(2)
        )
        this.orgTotalAfterTax = Number(
            this.inputedProductList.reduce((sum, item) => sum + Number(item.taxAmount || 0), 0).toFixed(2)
        )

        const disc = Math.max(Number(this.invoiceForm.discount) || 0, 0)
        this.invoiceForm.totalAmount = this.orgTotal

        if (this.invoiceForm.discountType === '%') {
            this.invoiceForm.taxTotal = Number((this.orgTotalAfterTax * (1 - Math.min(disc, 100) / 100)).toFixed(2))
        } else if (this.invoiceForm.discountType === '$') {
            this.invoiceForm.taxTotal = Number(Math.max(this.orgTotalAfterTax - disc, 0).toFixed(2))
        } else {
            this.invoiceForm.taxTotal = this.orgTotalAfterTax
        }

        this.recalculatePayment()
    }

    memberLists: any[] = []
    async findMmebers() {
        const res = await postApiWithAuth('/member/member-list/list-member', { name: this.memberSearch })
        this.memberLists = Array.isArray(res) ? res : []
    }

    memberForm: MmeberForm = {
        _id: '',
        memberCode: '',
        name: '',
        phone: '',
        email: ''
    }

    fillMemberInfo(data: any) {
        this.memberForm = data
        this.invoiceForm.memberId = data._id
    }

    paymentForm: InvoicePaymentDto = {
        method: '',
        amount: 0,
        balance: 0,
        findRedemption: '0.00'
    }

    addPaymentList() {
        const { method, amount } = this.paymentForm
        const paid = Number(amount)
        if (!method) {
            this.message.warning('Please select a payment method')
            return
        }
        if (!paid || paid <= 0) {
            this.message.warning('Payment amount must be greater than 0')
            return
        }

        this.inputedPaymentList = [
            ...this.inputedPaymentList,
            {
                method,
                amount: Number(paid.toFixed(2)),
                paymentTime: new Date().toISOString()
            }
        ]
        this.paymentForm.amount = 0
        this.recalculatePayment()
    }

    lastPaymentDialogOpen: boolean = false

    openPaymentDialg() {
        if (this.inputedProductList.length === 0) {
            this.message.warning('Please add at least one product')
            return
        }
        if (!this.invoiceForm.locationId) {
            this.message.warning('Please select a location')
            return
        }
        this.recalculateInvoiceTotal()
        this.lastPaymentDialogOpen = true
    }

    closePaymentDialg() {
        this.lastPaymentDialogOpen = false
    }

    private recalculatePayment() {
        const due = Number(this.invoiceForm.taxTotal || this.orgTotalAfterTax || 0)
        const totalPaid = this.inputedPaymentList.reduce(
            (sum: number, item: any) => sum + Number(item.amount || 0),
            0
        )
        const remaining = due - totalPaid
        this.paymentForm.balance = Number(Math.max(remaining, 0).toFixed(2))
        this.paymentForm.findRedemption = Math.max(-remaining, 0).toFixed(2)
    }

    removePayItem(index: number) {
        this.inputedPaymentList = this.inputedPaymentList.filter((_, i) => i !== index)
        this.recalculatePayment()
    }

    async submitPOSale() {
        if (this.isSubmitting) return
        if (this.inputedProductList.length === 0) {
            this.message.warning('Please add at least one product')
            return
        }
        if (!this.invoiceForm.locationId) {
            this.message.warning('Please select a location')
            return
        }
        if (this.paymentForm.balance > 0) {
            this.message.warning(`Remaining balance: $${this.paymentForm.balance.toFixed(2)}`)
            return
        }

        this.isSubmitting = true
        const finalDataSubmit = {
            ...this.invoiceForm,
            discount: this.invoiceForm.discount
                ? (this.invoiceForm.discountType === '%' ? this.invoiceForm.discount / 100 : this.invoiceForm.discount)
                : 0,
            invoiceItems: this.inputedProductList,
            invoicePayments: this.inputedPaymentList
        }

        const res = await postApiWithAuth('/invoice/create', finalDataSubmit)
        if (res?._id) {
            this.message.success('Invoice created successfully!')
            this.lastPaymentDialogOpen = false
            timer(2500)
                .pipe(takeUntilDestroyed(this.destroyRef))
                .subscribe(() => {
                    this.routeTo.navigate(['/invoice-detail'], { queryParams: { id: res._id } })
                })
        } else {
            this.isSubmitting = false
            this.message.error(res?.error || res?.message || res?.msg || 'Failed to create invoice')
        }
    }

    async findTaxInfoForSalePoint() {
        if (!this.taxInfoFilter.taxType || !this.taxInfoFilter.countryCode) return
        const res = await postApiWithAuth('/base/tax-information/sales-point', this.taxInfoFilter)
        if (!res || res.error) return

        const taxRate = Number(res.taxRate) || 0
        this.enterProductForm.taxRate = taxRate
        this.enterProductForm.taxRateDisplay = Number((taxRate * 100).toFixed(2))
        this.enterProductForm.taxCode = res.taxCode || ''
        this.enterProductForm.taxType = res.taxType || ''
        this.recalculateEnterProduct()
    }

    // Location data
    placeTotal: number = 0
    places: any[] = []
    placeOptions: ListOption[] = []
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

        const res = await postApiWithAuth(url, payload)
        if (!Array.isArray(res)) {
            this.message.error(res?.error || 'API request failed')
            return []
        }

        this.places = res
        this.placeTotal = res.length
        this.placeOptions = this.places.map((a: any) => ({
            value: a._id,
            label: `${a.placeCode} - ${a.placeName}`,
        }))

        return this.placeOptions
    }
}
