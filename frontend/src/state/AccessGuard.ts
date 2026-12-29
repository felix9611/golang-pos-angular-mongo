import { Injectable } from '@angular/core';
import { ActivatedRouteSnapshot, CanActivate, Router } from '@angular/router';
import { UserStoreService } from './user.service';
import { findMenuItemByPath } from '../app/component/tool-function';
import { firstValueFrom } from 'rxjs';
import { map, take } from 'rxjs/operators';

@Injectable({
    providedIn: 'root'
})
export class AccessGuard implements CanActivate {
    constructor(
        private userStoreService: UserStoreService, 
        private router: Router
    ) {}

    async canActivate(
        route: ActivatedRouteSnapshot,
    ) {
        if (!await this.userStoreService.isAuthenticated()) {
            this.router.navigate(['/login'])
            return false
        }

        const urlPath = route.url[0]?.path || ''
        
        return await firstValueFrom(this.userStoreService.menuRole$.pipe(
            take(1), // Only take one
            map((menuData: any) => {
                const hasAccess = !!findMenuItemByPath(menuData, urlPath);
                if (!hasAccess) {
                    this.router.navigate(['/'])
                }
                return hasAccess
            })
        ))
    }
}