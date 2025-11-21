package com.cuacacuci.ui.navigation

import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.navigation.NavHostController
import androidx.navigation.compose.NavHost
import androidx.navigation.compose.composable
import androidx.navigation.compose.rememberNavController
import com.cuacacuci.ui.screens.DashboardScreen
import com.cuacacuci.ui.screens.ForecastScreen
import com.cuacacuci.ui.screens.LocationsScreen
import com.cuacacuci.ui.screens.SettingsScreen

@Composable
fun AppNavigation(
    modifier: Modifier = Modifier,
    navController: NavHostController = rememberNavController()
) {
    NavHost(
        navController = navController,
        startDestination = "dashboard",
        modifier = modifier
    ) {
        composable("dashboard") {
            DashboardScreen(navController = navController)
        }
        composable("forecast") {
            ForecastScreen(navController = navController)
        }
        composable("locations") {
            LocationsScreen(navController = navController)
        }
        composable("settings") {
            SettingsScreen(navController = navController)
        }
    }
}