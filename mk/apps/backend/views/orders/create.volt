<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0"><a href="/admin/orders/create">Tambah Order</a></h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a aria-label="Dashboard" href="/admin"><i class="fa-solid fa-house"></i></a></li>
			<li class="breadcrumb-item"><a href="/admin/orders">Order List</a></li>
			<li class="breadcrumb-item"><a href="/admin/orders/create/buyer_id:{{ buyer.id }}">Tambah</a></li>
		</ol>
	</nav>
</div>
<div class="card">
<div class="card-header">
	<h2 class="card-title h6 mb-0">Tambah Order</h2>
</div>
<div class="card-body">
		{{ flashSession.output() }}
	{{ tag.form(['action': '/admin/orders/create/buyer_id:' ~ buyer.id ~ (productCategoryId ? '/product_category_id:' ~ productCategoryId : '') ~ (keyword ? '/keyword:' ~ keyword : '') ~ (pagination.current > 1 ? '/page:' ~ pagination.current : '')]) }}
		<table class="table table-striped">
			<tr>
				<td>
					<b><font color="#000099"><i class="fa-solid fa-user"></i> Pembeli :</font></b>
				</td>
				<td>
					{{ tag.inputText('name', buyer.name, ['placeholder': 'Nama', 'class': 'form-control']) }}
				</td>
				<td>
					<b><font color="#000099"><i class="fa-solid fa-mobile-screen-button"></i> Nomor HP :</font></b>
				</td>
				<td>
					{{ buyer.mobilePhone }}
				</td>
			</tr>
			<tr>
				<td>
					<b><font color="#000099"><i class="fa-solid fa-location-dot"></i> Alamat :</font></b>
				</td>
				<td colspan="3">
					{{ tag.inputText('address', buyer.address, ['placeholder': 'Alamat', 'class': 'form-control']) }}
				</td>
			</tr>
			<tr>
				<td>
					<b><font color="#000099"><i class="fa-solid fa-house"></i> Kelurahan :</font></b>
				</td>
				<td>
					{{ buyer.village.name }}
				</td>
				<td>
					<b><font color="#000099"><i class="fa-solid fa-map"></i> Kecamatan :</font></b>
				</td>
				<td>
					{{ buyer.village.subdistrict.name }}
				</td>
			</tr>
			{% if orderProducts %}
			<tr>
				<td class="text-nowrap">
					<b><font color="#000099"><i class="fa-solid fa-calendar-days"></i> Pengantaran :</font></b>
				</td>
				<td>
					{{ tag.selectField('scheduled_delivery', deliveryDatetimes, order.scheduledDelivery, []) }}
				</td>
				<td>
					{% if coupons %}
						<b><font color="#000099"><i class="fa-solid fa-tag"></i> Voucher :</font></b>
					{% endif %}
				</td>
				<td>
					{% if coupons %}
						{{ tag.selectField('coupon_id', coupons, order.couponId, [], null, '-') }}
					{% endif %}
				</td>
			</tr>
			<tr>
				<td>
					<b><font color="#000099"><i class="fa-solid fa-cart-shopping"></i> Produk :</font></b>
				</td>
				<td></td>
				<td></td>
				<td></td>
			</tr>
			{% for item in orderProducts %}
			<tr>
				<td class="text-nowrap">
					<b>{{ item.name }}</b>
					{% if !buyer.merchantId %}
						<br>
						<i class="fa-solid fa-user"></i> {{ item.company }}
						<br>
						<i class="fa-solid fa-mobile-screen-button"></i> {{ item.mobile_phone }}
						<br>
						<i class="fa-solid fa-location-dot"></i> {{ item.address }}
					{% endif %}
				</td>
				<td class="text-nowrap">
					{{ tag.selectField('quantity[' ~ item.id ~ ']', item.quantities, item.quantity, ['id': 'quantity_' ~ item.id, 'class': 'quantity', 'data-id': item.id]) }}
					x Rp. {{ item.price | number_format }} @ {{ item.stock_unit }}
				</td>
				<td><b>Rp. {{ (item.quantity * item.price) | number_format }}</b></td>
				<td>
					<a type="button" class="remove btn btn-danger btn-sm" data-id="{{ item.id }}"><i class="fa-solid fa-cart-arrow-down"></i></a>
				</td>
			</tr>
			{% endfor %}
			<tr>
				<td>
					<b><font color="#000099"><i class="fa-solid fa-basket-shopping"></i> Subtotal :</font></b>
					<br>
					<b>Rp. {{ order.originalBill | number_format }}</b>
				</td>
				<td>
					<b><font color="#000099"><i class="fa-solid fa-paper-plane"></i> Ongkos Kirim :</font></b>
					<br>
					<b>
					{% if order.shippingCost %}
						Rp. {{ order.shippingCost | number_format }}
					{% else %}
						-
					{% endif %}
					</b>
				</td>
				<td>
					<b><font color="#000099"><i class="fa-solid fa-square-minus"></i> Diskon :</font></b>
					<br>
					<b>
					{% if order.discount %}
						Rp. {{ order.discount | number_format }}
					{% else %}
						-
					{% endif %}
					</b>
				</td>
				<td>
					<b><font color="#000099"><i class="fa-solid fa-bag-shopping"></i> Total :</font></b>
					<br>
					<b>Rp. {{ order.finalBill | number_format }}</b>
				</td>
			</tr>
			<tr>
				<td colspan="4"><button type="submit" class="btn btn-primary"><i class="fa-solid fa-check"></i> SIMPAN</button></td>
			</tr>
			{% else %}
			<tr>
				<td colspan="4">Keranjang belanja kosong, silahkan isi dengan produk yang terdaftar di bawah.</td>
			</tr>
			{% endif %}
		</table>
	{{ tag.close('form') }}
	{{ tag.form(['action': '/admin/orders/create/buyer_id:' ~ buyer.id, 'method': 'GET', 'id': 'search']) }}
		<table class="table table-striped">
			<tr>
				<td bgcolor="#e0ebeb">
					<strong>Kategori Produk</strong>
					{{ tag.selectField('product_category_id', productCategories, productCategoryId, [], ['id', 'name'], '- semua kategori -') }}
					<strong>Nama Produk</strong>
					{{ tag.inputText('keyword', keyword, ['placeholder': 'Nama produk']) }}
					<button type="submit" class="btn btn-primary btn-sm"><i class="fa-solid fa-magnifying-glass"></i> Cari</button>
				</td>
			</tr>
		</table>
	{{ tag.close('form') }}
	{% if products %}
		<div class="row">
		{% for product in products %}
			<div class="col-md-4 card">
				<div class="card-body text-center">
					{{ tag.form(['action': '/admin/orders/add_product/buyer_id:' ~ buyer.id ~ (productCategoryId ? '/product_category_id:' ~ productCategoryId : '') ~ (keyword ? '/keyword:' ~ keyword : '') ~ (pagination.current > 1 ? '/page:' ~ pagination.current : '')]) }}
						<img src="/assets/image/{% if product.picture %}{{ product.thumbnails[0] }}{% else %}no_picture_120.png{% endif %}" border="0" width="150" height="150">
						<br>
						<strong>{{ product.name }}</strong>
						<br>
						Rp. {{ product.price | number_format }} @ {{ product.stockUnit }}
						<br>
						<strong><i class="fa-solid fa-user"></i> {{ product.company }}</strong>
						<br>
						<strong><i class="fa-solid fa-mobile-screen-button"></i> {{ product.mobilePhone }}</strong>
						<br>
						<strong><i class="fa-solid fa-location-dot"></i> {{ product.address }}</strong>
						<br>
						{{ tag.inputHidden('user_product_id', product.id) }}
						{{ tag.selectField('quantity', product.quantities, null, []) }}
						<button type="submit" class="btn btn-primary"><i class="fa-solid fa-cart-plus"></i></button>
					{{ tag.close('form') }}
				</div>
			</div>
		{% endfor %}
		</div>
	{% else %}
		<div class="card">
			<div class="card-body">Belum ada produk</div>
		</div>
	{% endif %}
	{% if pagination.last > 1 %}
	<div class="weepaging">
		<p>
			<b>Halaman:</b>&nbsp;&nbsp;
			{% for i in pages %}
				{% if i == pagination.current %}
					<b>{{ i }}</b>
				{% else %}
					<a href="/admin/orders/create/buyer_id:{{ buyer.id }}{% if productCategoryId %}/product_category_id:{{ productCategoryId }}{% endif %}{% if keyword %}/keyword:{{ keyword }}{% endif %}/page:{{ i }}">{{ i }}</a>
				{% endif %}
			{% endfor %}
		</p>
	</div>
	{% endif %}
	</div>
</div>
<script>
	let coupon = document.querySelector('#coupon_id'), scheduled_delivery = document.querySelector('#scheduled_delivery');
	document.querySelector('#search').addEventListener('submit', event => {
		let url = event.target.action, replacement = {' ': '+', ':': '', '\/': ''};
		event.preventDefault(),
		event.target.product_category_id.value && (url += '/product_category_id:' + event.target.product_category_id.value),
		event.target.keyword.value && (url += '/keyword:' + event.target.keyword.value.trim().replace(/ |:|\//g, match => {
			return replacement[match]
		})),
		location.href = url
	}, false),
	coupon && (coupon.addEventListener('change', event => {
		let form = document.createElement('form'), input = document.createElement('input');
		form.method = 'POST',
		form.action = '/admin/orders/apply_coupon/buyer_id:{{ buyer.id }}{% if productCategoryId %}/product_category_id:{{ productCategoryId }}{% endif %}{% if keyword %}/keyword:{{ keyword }}{% endif %}{% if pagination.current > 1 %}/page:{{ pagination.current }}{% endif %}',
		input.type = 'hidden',
		input.name = event.target.name,
		input.value = event.target.value,
		form.appendChild(input),
		document.body.appendChild(form),
		form.submit()
	}, false)),
	scheduled_delivery && (scheduled_delivery.addEventListener('change', event => {
		let form = document.createElement('form'), input = document.createElement('input');
		form.method = 'POST',
		form.action = '/admin/orders/set_delivery/buyer_id:{{ buyer.id }}{% if productCategoryId %}/product_category_id:{{ productCategoryId }}{% endif %}{% if keyword %}/keyword:{{ keyword }}{% endif %}{% if pagination.current > 1 %}/page:{{ pagination.current }}{% endif %}',
		input.type = 'hidden',
		input.name = event.target.name,
		input.value = event.target.value,
		form.appendChild(input),
		document.body.appendChild(form),
		form.submit()
	}, false)),
	document.querySelectorAll('.remove').forEach(product => {
		product.addEventListener('click', event => {
			if (!confirm('Anda yakin ingin menghapus produk ini ?')) {
				return !1
			}
			let form = document.createElement('form'), input = document.createElement('input');
			form.method = 'POST',
			form.action = '/admin/orders/remove_product/buyer_id:{{ buyer.id }}{% if productCategoryId %}/product_category_id:{{ productCategoryId }}{% endif %}{% if keyword %}/keyword:{{ keyword }}{% endif %}{% if pagination.current > 1 %}/page:{{ pagination.current }}{% endif %}',
			input.type = 'hidden',
			input.name = 'user_product_id',
			input.value = event.target.parentNode.dataset.id,
			form.appendChild(input),
			document.body.appendChild(form),
			form.submit()
		}, false)
	}),
	document.querySelectorAll('.quantity').forEach(product => {
		product.addEventListener('click', event => {
			let form = document.createElement('form'), input_id = document.createElement('input'), input_quantity = document.createElement('input');
			form.method = 'POST',
			form.action = '/admin/orders/add_product/buyer_id:{{ buyer.id }}{% if productCategoryId %}/product_category_id:{{ productCategoryId }}{% endif %}{% if keyword %}/keyword:{{ keyword }}{% endif %}{% if pagination.current > 1 %}/page:{{ pagination.current }}{% endif %}',
			input_id.type = 'hidden',
			input_id.name = 'user_product_id',
			input_id.value = event.target.parentNode.dataset.id,
			input_quantity.type = 'hidden',
			input_quantity.name = 'quantity',
			input_quantity.value = event.target.parentNode.value,
			form.appendChild(input_id),
			form.appendChild(input_quantity),
			document.body.appendChild(form),
			form.submit()
		}, false)
	})
</script>
