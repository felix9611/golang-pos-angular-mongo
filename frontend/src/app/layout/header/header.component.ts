import { Component, DestroyRef, HostListener, inject, OnInit } from '@angular/core'
import { CommonModule } from '@angular/common'
import { RouterLink, RouterModule } from '@angular/router'
import { MatIconModule } from '@angular/material/icon'
import { MatButtonModule } from '@angular/material/button'
import { UserStoreService } from '../../../state/user.service'
import { UserInfo } from '../../../state/interface'
import { TasksNoticeComponent } from '../../component/components/task-notice/task-notice.component'
import { takeUntilDestroyed } from '@angular/core/rxjs-interop'

@Component({
  selector: 'app-header',
  imports: [
    CommonModule, 
    RouterLink, 
    RouterModule, 
    MatIconModule, 
    MatButtonModule,
    TasksNoticeComponent
],
  templateUrl: './header.component.html',
  styleUrl: './header.component.css'
})
export class HeaderComponent implements OnInit{
    private destroyRef = inject(DestroyRef)
    constructor(private userService: UserStoreService) {}

    isMenuExpanded: boolean = window.innerWidth > 700 // Expand only on large screens
    screenWidth: number = window.innerWidth
    
    @HostListener('window:resize', ['$event'])
    onResize(event: any) {
        this.screenWidth = window.innerWidth;
        this.isMenuExpanded = this.screenWidth > 700
    }

    userInfo: UserInfo = { 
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

    ngOnInit() {
        this.userService.user$
            .pipe(takeUntilDestroyed(this.destroyRef))
            .subscribe(user => {
                this.userInfo = user
        })
    }

    logout() {
        this.userService.logout()
    }

    menuLists = [
        {
            path: '',
            name: 'Home',
            icon: false,
        },
        {
            path: 'product-list',
            name: 'Products',
            icon: false,
        },
        {
            path: 'store',
            name: 'Store',
            icon: false,
        },
        {
            name: 'shopping_cart',
            icon: true,

        }
    ]
}