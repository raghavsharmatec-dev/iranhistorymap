<!--
<template>

	<section id='table' class="card">

		<div class='table-header'>
			<div class='title select'>{{$t("table")["selectAll"]}}</div>
			<div class='title' v-for="title in headerTitles">{{title}}</div>
		</div>

		<div class='rows'>
			<div class='row' v-for="x in headerTitles">
				<div class='item'><input type="checkbox" name="test"/></div>
				<nuxt-link tag="div" to="/" class='item' v-for="title in headerTitles">{{title}}</nuxt-link>
			</div>
		</div>

		<div class='table-footer'>
			<div class='buttons'>
				<svg width="7" height="10" viewBox="0 0 7 10" fill="none" xmlns="http://www.w3.org/2000/svg">
					<path d="M1.40527 9.25293L5.60527 4.95288L1.40527 0.75293" stroke="#FFC05C" stroke-miterlimit="10" stroke-linecap="round" stroke-linejoin="round"/>
				</svg>
				<svg width="6" height="10" viewBox="0 0 6 10" fill="none" xmlns="http://www.w3.org/2000/svg">
					<path d="M5.19189 0.76123L0.991898 5.06128L5.19189 9.26123" stroke="#D1D1D1" stroke-miterlimit="10" stroke-linecap="round" stroke-linejoin="round"/>
				</svg>
			</div>

			<div class='counter'>
				<span class='number'>1-10</span>
				<span class='dash'>از</span>
				<span class='total'>10</span>
			</div>

			<div class='per-page'>
				<span>تعداد در هر صفحه: </span>
				<div class='dropdown'>
					<svg width="7" height="4" viewBox="0 0 7 4" fill="none" xmlns="http://www.w3.org/2000/svg">
						<path class="multi-stroke" d="M1.05078 0.76123L3.55078 3.26123L6.05078 0.76123" stroke="#909090" stroke-linecap="round" stroke-linejoin="round"/>
					</svg>

					<span>30</span>

					<div class='menu card'>
						<div class='option'>30</div>
						<div class='option'>50</div>
						<div class='option'>100</div>
					</div>

				</div>
			</div>
		</div>

	</section>

</template>

<script>

	export default {
		data(){
			return{
				headerTitles:['تصویر','نام','شناسه','وضعیت','قیمت','ایجاد کننده','مدیا تایپ',],
			}

		}
	}

</script>

<style lang="scss" scoped>

	@import "assets/style/style";

	#table{
		padding: 0px 10px;
		.table-header{
			padding: 20px 10px;
			display: flex;
			justify-content: space-between;

			.title{
				text-align: center;
				font-size: $font-size + 5;
				color: var(&#45;&#45;color-text-primary);
				width: 100%;
				font-weight: 500;
        cursor: pointer;
			}
		}

		.rows{
			.row{
				padding: 10px;
				display: flex;
				justify-content: space-between;
				font-size: $font-size + 2;
				color: var(&#45;&#45;color-text-table);
				border-bottom: 1px solid var(&#45;&#45;color-table-border);

				.item{
					width: 100%;
					text-align: center;

					&.pointer{
						cursor: pointer;
					}
				}
			}
		}

		.table-footer{
			padding: 20px 30px;
			display: flex;
			align-items: center;
			font-size: $font-size - 1;
			color: var(&#45;&#45;color-text-table);

			.buttons{
				width: 30px;
				display: flex;
				justify-content: space-between;
				direction: rtl;
			}

			.counter{
				margin: 0px 15px;
			}

			.per-page{
				display: flex;
				align-items: center;
				font-weight: 300;
				.dropdown{
					margin: 0px 8px;
					border-bottom: 1px solid var(&#45;&#45;color-text-table);
					position: relative;
					cursor: pointer;
					width: 30px;
					text-align: center;

					&:hover{
						svg{
							transform: rotate(-180deg);
						}
						.menu{
							max-height: 200px;
						}

					}
				}

				.menu{
					position: absolute;
					background-color: var(&#45;&#45;color-header-bg);

					width: 100%;
					border-radius: 0px 0px 6px 6px;
					color: var(&#45;&#45;color-text-table);
					max-height: 0px;
					overflow: hidden;

					.option{
						text-align: center;
						padding: 5px 0px;
						border-top: 1px solid var(&#45;&#45;color-table-border);
						cursor: pointer;
					}

				}
			}

		}


	}

</style>
-->
