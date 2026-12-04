<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0"><a href="/admin/orders/{{ order.id }}">Detail Order #{{ order.code }}</a></h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a aria-label="Dashboard" href="/admin"><i class="fa-solid fa-house"></i></a></li>
			<li class="breadcrumb-item"><a href="/admin/orders">Order List</a></li>
			<li class="breadcrumb-item"><a href="/admin/orders{{ order.id }}">Detail Order #{{ order.code }}</a></li>
		</ol>
	</nav>
</div>
<div class="card">
<div class="card-header">
	<h2 class="card-title h6 mb-0">Detail Order #{{ order.code }}</h2>
	{% if order.status === 'COMPLETED' %}
	<span style="float:right;margin-top:-20px">
		<a href="javascript:void(0)" onclick="let popup=window.open('/admin/orders/{{ order.id }}/print','popup','height=800,width=800,resizeable=no,scrollbars=yes,toolbar=no,status=no');window.focus&&popup.focus()" title="Print Invoice"><i class="fa-solid fa-print fa-2x"></i></a>
	</span>
	{% endif %}
</div>
<div class="card">
<div class="card-body">
		{{ flashSession.output() }}
	<div class="table-responsive">
		<table class="table table-striped align-middle">
			<tr>
				<td style="background:#{% if order.status == 'COMPLETED' %}CCFFCC{% elseif order.status == 'CANCELLED' %}E6B800{% else %}FFCCCC{% endif %}">
					<b><i class="fa-solid fa-tag"></i> Status</b>
					<br>
					<strong>
						<i class="fa-solid fa-{% if order.status == 'COMPLETED' %}check-circle{% elseif order.status == 'CANCELLED' %}times-circle{% else %}paper-plane{% endif %}"></i>
						{{ order.status }}
					</strong>
				</td>
				{% if order.status === 'HOLD' %}
				<td class="text-end">
					<form method="POST" action="/admin/orders/{{ order.id }}/complete">
						<button type="submit" class="complete btn btn-primary"><i class="fa-solid fa-check"></i> COMPLETE</button>
					</form>
				</td>
				<td colspan="2">
					<form method="POST" action="/admin/orders/{{ order.id }}/cancel">
						<input class="form-control" type="text" name="cancellation_reason" placeholder="Alasan pembatalan">
						<button type="submit" class="cancel btn btn-danger"><i class="fa-solid fa-xmark"></i> CANCEL</button>
					</form>
				</td>
				{% else %}
				<td colspan="3"></td>
				{% endif %}
			</tr>
			<tr>
				<td colspan="2">
					<b><i class="fa-solid fa-bag-shopping"></i> Total</b>
					<br>
					<strong>
					{% if order.coupon %}
						<span style="text-decoration:line-through">Rp. {{ order.originalBill | number_format }}</span>&nbsp;&nbsp;
						Rp. {{ order.finalBill | number_format }}
					{% else %}
						Rp. {{ order.originalBill | number_format }}
					{% endif %}
					</strong>
				</td>
				<td colspan="2">
					<b><i class="fa-solid fa-square-check"></i> Biaya Admin</b>
					<br>
					Rp. {{ order.adminFee | number_format }}
				</td>
			</tr>
			<tr>
				<td style="width:25%">
					<b><i class="fa-regular fa-id-badge"></i> Pembeli :</b>
				</td>
				<td style="width:25%">
					<b><i class="fa-solid fa-user"></i> Nama</b>
					<br>
					{{ order.name }}
				</td>
				<td style="width:25%">
					<b><i class="fa-solid fa-mobile-screen-button"></i> Nomor HP</b>
					<br>
					{{ order.mobilePhone }}
				</td>
				<td style="width:25%">
					<b><i class="fa-solid fa-location-dot"></i> Alamat</b>
					<br>
					{{ order.address }}, Kelurahan {{ village.name }}, Kecamatan {{ village.subdistrict.name }}
				</td>
			</tr>
			<tr>
				<td>
					<b><i class="fa-regular fa-id-badge"></i> Penjual :</b>
				</td>
				<td>
					<b><i class="fa-solid fa-user"></i> Nama</b>
					<br>
					{{ order.merchant.name }}
					<br>
					({{ order.merchant.company }})
				</td>
				<td>
					<b><i class="fa-solid fa-mobile-screen-button"></i> Nomor HP</b>
					<br>
					{{ order.mobilePhone }}
				</td>
				<td>
					<b><i class="fa-solid fa-location-dot"></i> Alamat</b>
					<br>
					{{ order.merchant.address }}
				</td>
			</tr>
			<tr>
				<td>
					<b><i class="fa-solid fa-calendar-days"></i> Tanggal Order</b>
					<br>
					{{ order.createdAt | datetime }}
				</td>
				<td>
					<b><i class="fa-regular fa-calendar"></i> Jadwal Pengantaran</b>
					<br>
					{{ order.scheduledDelivery | datetime }}
				</td>
				<td colspan="2">
					<b><i class="fa-regular fa-calendar-check"></i> Aktual Pengantaran</b>
					<br>
					{% if order.status == 'COMPLETED' %}
					{{ order.actualDelivery | datetime }}
					{% else %}
					-
					{% endif %}
				</td>
			</tr>
			<tr>
				<td colspan="4">
					<b><i class="fa-regular fa-comment"></i> Catatan Tambahan</b><br>
					{{ order.note | orElse('-') }}
				</td>
			</tr>
			<tr>
				<td colspan="4">
					<b><i class="fa-solid fa-cart-shopping"></i> Produk</b>
				</td>
			</tr>
			{% for item in order.getRelated('orderProducts', ['parentId IS NULL']) %}
			<tr>
				<td colspan="2">
					<b>{{ item.name }}</b><br>
					{{ item.quantity }} x Rp. {{ item.price | number_format }} @ {{ item.stockUnit }}
				</td>
				<td colspan="2">Rp. {{ (item.quantity * item.price) | number_format }}</td>
			</tr>
			{% endfor %}
			<tr>
				<td>
					<b><i class="fa-solid fa-basket-shopping"></i> Subtotal</b>
					<br>
					Rp. {{ order.originalBill | number_format }}
				</td>
				<td>
					<b><i class="fa-solid fa-paper-plane"></i> Ongkos Kirim</b>
					<br>
					{% if order.shippingCost %}Rp. {{ order.shippingCost | number_format }}{% else %}-{% endif %}
				</td>
				<td>
					<b><i class="fa-solid fa-square-minus"></i> Diskon</b>
					<br>
					{% if order.discount %}Rp. {{ order.discount | number_format }}{% else %}-{% endif %}
				</td>
				<td>
					<b><i class="fa-solid fa-bag-shopping"></i> Total</b>
					<br>
					Rp. {{ order.finalBill | number_format }}
				</td>
			</tr>
		</table>
	</div>
	</div>
</div>
</div>
