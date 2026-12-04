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
		<div class="row g-2 align-items-end mb-3">
			<div class="col-sm-6 col-lg">
				<b><i class="fa-solid fa-user"></i> Pembeli :</b>
			</div>
			<div class="col-sm-6 col-lg">
				{{ tag.inputText('name', buyer.name, ['placeholder': 'Nama', 'class': 'form-control']) }}
			</div>
			<div class="col-sm-6 col-lg">
				<b><i class="fa-solid fa-mobile-screen-button"></i> Nomor HP :</b>
			</div>
			<div class="col-sm-6 col-lg">
				{{ buyer.mobilePhone }}
			</div>
		</div>
		<div class="row g-2 align-items-end mb-3">
			<div class="col-sm-6 col-lg">
				<b><i class="fa-solid fa-location-dot"></i> Alamat :</b>
			</div>
			<div class="col-sm-6 col-lg">
				{{ tag.inputText('address', buyer.address, ['placeholder': 'Alamat', 'class': 'form-control']) }}
			</div>
		</div>
		<div class="row g-2 align-items-end mb-3">
			<div class="col-sm-6 col-lg">
				<b><i class="fa-solid fa-house"></i> Kelurahan :</b>
			</div>
			<div class="col-sm-6 col-lg">
				{{ buyer.village.name }}
			</div>
			<div class="col-sm-6 col-lg">
				<b><i class="fa-solid fa-map"></i> Kecamatan :</b>
			</div>
			<div class="col-sm-6 col-lg">
				{{ buyer.village.subdistrict.name }}
			</div>
		</div>
		{% if orderProducts %}
		<div class="row g-2 align-items-end mb-3">
			<div class="col-sm-6 col-lg">
				<b><i class="fa-solid fa-calendar-days"></i> Pengantaran :</b>
			</div>
			<div class="col-sm-6 col-lg">
				{{ tag.selectField('scheduled_delivery', deliveryDatetimes, order.scheduledDelivery, ['class': 'form-select']) }}
			</div>
			<div class="col-sm-6 col-lg">
				{% if coupons %}
					<b><i class="fa-solid fa-tag"></i> Voucher :</b>
				{% endif %}
			</div>
			<div class="col-sm-6 col-lg">
				{% if coupons %}
					{{ tag.selectField('coupon_id', coupons, order.couponId, ['class': 'form-select'], null, '-') }}
				{% endif %}
			</div>
		</div>
		<div class="row g-2 align-items-end mb-3">
			<div class="col-sm-6 col-lg">
				<b><i class="fa-solid fa-cart-shopping"></i> Produk :</b>
			</div>
			<div class="col-sm-6 col-lg">
				
			</div>
			<div class="col-sm-6 col-lg">
				
			</div>
			<div class="col-sm-6 col-lg">
				
			</div>
		</div>
		{% for item in orderProducts %}
		<div class="row g-2 align-items-end mb-3">
			<div class="col-sm-6 col-lg">
				<b>{{ item.name }}</b>
				{% if !buyer.merchantId %}
					<br>
					<i class="fa-solid fa-user"></i> {{ item.company }}
					<br>
					<i class="fa-solid fa-mobile-screen-button"></i> {{ item.mobile_phone }}
					<br>
					<i class="fa-solid fa-location-dot"></i> {{ item.address }}
				{% endif %}
			</div>
			<div class="col-sm-6 col-lg">
				{{ tag.selectField('quantity[' ~ item.id ~ ']', item.quantities, item.quantity, ['id': 'quantity_' ~ item.id, 'class': 'form-select quantity', 'data-id': item.id]) }}
				x Rp. {{ item.price | number_format }} @ {{ item.stock_unit }}
			</div>
			<div class="col-sm-6 col-lg">
				<b>Rp. {{ (item.quantity * item.price) | number_format }}</b>
			</div>
			<div class="col-sm-6 col-lg">
				<a type="button" class="remove btn btn-danger btn-sm" data-id="{{ item.id }}"><i class="fa-solid fa-cart-arrow-down"></i></a>
			</div>
		</div>
		{% endfor %}
		<div class="row g-2 align-items-end mb-3">
			<div class="col-sm-6 col-lg">
				<label class="form-label fw-semibold"><i class="fa-solid fa-basket-shopping"></i> Subtotal</label>
				<b>Rp. {{ order.originalBill | number_format }}</b>
			</div>
			<div class="col-sm-6 col-lg">
				<label class="form-label fw-semibold"><i class="fa-solid fa-paper-plane"></i> Ongkos Kirim</label>
				<b>
				{% if order.shippingCost %}
					Rp. {{ order.shippingCost | number_format }}
				{% else %}
					-
				{% endif %}
				</b>
			</div>
			<div class="col-sm-6 col-lg">
				<label class="form-label fw-semibold"><i class="fa-solid fa-square-minus"></i> Diskon</label>
				<b>
				{% if order.discount %}
					Rp. {{ order.discount | number_format }}
				{% else %}
					-
				{% endif %}
				</b>
			</div>
			<div class="col-sm-6 col-lg">
				<label class="form-label fw-semibold"><i class="fa-solid fa-bag-shopping"></i> Total</label>
				<b>Rp. {{ order.finalBill | number_format }}</b>
			</div>
		</div>
		<div class="mb-3">
			<button type="submit" class="btn btn-primary"><i class="fa-solid fa-check"></i> SIMPAN</button>
		</div>
		{% else %}
		<div class="mb-3">
			Keranjang belanja kosong, silahkan isi dengan produk yang terdaftar di bawah.
		</div>
		{% endif %}
	{{ tag.close('form') }}
	{{ tag.form(['action': '/admin/orders/create/buyer_id:' ~ buyer.id, 'method': 'GET', 'id': 'search']) }}
		<div class="mb-3">
			<strong>Kategori Produk</strong>
			{{ tag.selectField('product_category_id', productCategories, productCategoryId, ['class': 'form-select'], ['id', 'name'], '- semua kategori -') }}
			<strong>Nama Produk</strong>
			{{ tag.inputText('keyword', keyword, ['class': 'form-control', 'placeholder': 'Nama produk']) }}
			<button type="submit" class="btn btn-primary btn-sm"><i class="fa-solid fa-magnifying-glass"></i> Cari</button>
		</div>
	{{ tag.close('form') }}
	{% if products %}
		<div class="row">
		{% for product in products %}
			<div class="col-md-4 card">
				<div class="card-body text-center">
					{{ tag.form(['action': '/admin/orders/add_product/buyer_id:' ~ buyer.id ~ (productCategoryId ? '/product_category_id:' ~ productCategoryId : '') ~ (keyword ? '/keyword:' ~ keyword : '') ~ (pagination.current > 1 ? '/page:' ~ pagination.current : '')]) }}
						<img src="/assets/image/{% if product.picture %}{{ product.thumbnails[0] }}{% else %}no_picture_120.png{% endif %}" width="150" height="150">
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
						{{ tag.selectField('quantity', product.quantities, null, ['class': 'form-select']) }}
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
	<nav aria-label="Halaman">
		<ul class="pagination pagination-sm flex-wrap mb-0">
			{% for i in pages %}
			{% if i == pagination.current %}
			<li class="page-item active" aria-current="page"><span class="page-link">{{ i }}</span></li>
			{% else %}
			<li class="page-item"><a class="page-link" href="/admin/orders/create/buyer_id:{{ buyer.id }}{% if productCategoryId %}/product_category_id:{{ productCategoryId }}{% endif %}{% if keyword %}/keyword:{{ keyword }}{% endif %}/page:{{ i }}">{{ i }}</a></li>
			{% endif %}
			{% endfor %}
		</ul>
	</nav>
	{% endif %}
	</div>
</div>
<script>
	let coupon = document.querySelector('#coupon_id'), scheduled_delivery = document.querySelector('#scheduled_delivery');
	document.querySelector('#search')?.addEventListener('submit', event => {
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
