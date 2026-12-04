<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0"><a href="/orders/{{ order.id }}">Detail Order #{{ order.code }}</a></h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a aria-label="Dashboard" href="/"><i class="fa-solid fa-house"></i></a></li>
			<li class="breadcrumb-item"><a href="/orders">Order List</a></li>
			<li class="breadcrumb-item"><a href="/orders{{ order.id }}">Detail Order #{{ order.code }}</a></li>
		</ol>
	</nav>
</div>
<div class="card">
<div class="card-header">
	<h2 class="card-title h6 mb-0">Detail Order #{{ order.code }}</h2>
	{% if order.status === 'COMPLETED' %}
	<span style="float:right;margin-top:-20px">
		<a href="javascript:void(0)" onclick="let popup=window.open('/orders/{{ order.id }}/print','popup','height=800,width=800,resizeable=no,scrollbars=yes,toolbar=no,status=no');window.focus&&popup.focus()" title="Print Invoice"><i class="fa-solid fa-print fa-2x"></i></a>
	</span>
	{% endif %}
</div>
<div class="card">
<div class="card-body">
		{{ flashSession.output() }}
	<table class="table table-striped">
		<tr>
			<td style="background:#{% if order.status == 'COMPLETED' %}CCFFCC{% elseif order.status == 'CANCELLED' %}E6B800{% else %}FFCCCC{% endif %}" colspan="2" width="40%">
				<b>Status Order</b>
				<br>
				<font size="4">
					<strong>
						<i class="fa-solid fa-{% if order.status == 'COMPLETED' %}check-circle{% elseif order.status == 'CANCELLED' %}times-circle{% else %}paper-plane{% endif %}"></i>
						{{ order.status }}
					</strong>
				</font>
			</td>
			{% if order.status === 'HOLD' %}
			<td class="text-end">
				<form method="POST" action="/orders/{{ order.id }}/complete">
					<button type="submit" class="complete btn btn-primary"><i class="fa-solid fa-check"></i> COMPLETE</button>
				</form>
			</td>
			<td>
				<form method="POST" action="/orders/{{ order.id }}/cancel">
					<input type="text" name="cancellation_reason" placeholder="Alasan pembatalan">
					<button type="submit" class="cancel btn btn-danger"><i class="fa-solid fa-xmark"></i> CANCEL</button>
				</form>
			</td>
			{% else %}
			<td colspan="2"></td>
			{% endif %}
		</tr>
		<tr>
			<td bgcolor="#e0ebeb" colspan="2">
				<b><font color="#000099">Total Tagihan</font></b>
				<br>
				<font size="6">
					<strong>
					{% if order.coupon %}
						<span style="text-decoration:line-through">Rp. {{ number_format(order.originalBill) }}</span>&nbsp;&nbsp;
						Rp. {{ number_format(order.finalBill) }}
					{% else %}
						Rp. {{ number_format(order.originalBill) }}
					{% endif %}
					</strong>
				</font>
			</td>
			<td bgcolor="#E0EBEB" colspan="2">
				<b><font color="#000099">Biaya Admin</font></b>
				<br>
				Rp. {{ number_format(order.adminFee) }}
			</td>
		</tr>
		<tr>
			<td>
				<b><font color="#000099">Pembeli :</font></b>
			</td>
			<td>
				<b><font color="#000099">Nama</font></b>
				<br>
				{{ order.name }}
			</td>
			<td colspan="2">
				<b><font color="#000099">Nomor HP</font></b>
				<br>
				{{ order.mobilePhone }}
			</td>
		</tr>
		<tr>
			<td>&nbsp;</td>
			<td colspan="3">
				<b><font color="#000099">Alamat</font></b>
				<br>
				{{ order.address }}
			</td>
		</tr>
		<tr>
			<td>&nbsp;</td>
			<td>
				<b><font color="#000099">Kelurahan</font></b>
				<br>
				{{ village.name }}
			</td>
			<td colspan="2">
				<b><font color="#000099">Kecamatan</font></b>
				<br>
				{{ village.subdistrict.name }}
			</td>
		</tr>
		<tr>
			<td>
				<b><font color="#000099">Tgl. Order</font></b>
				<br>
				{{ date('Y-m-d H:i', strtotime(order.createdAt)) }}
			</td>
			<td>
				<b><font color="#000099">Jadwal Pengantaran</font></b>
				<br>
				{{ date('Y-m-d H:i', strtotime(order.scheduledDelivery)) }}
			</td>
			<td colspan="2">
				<b><font color="#000099">Aktual Pengantaran</font></b>
				<br>
				{% if order.status == 'COMPLETED' %}
				{{ date('Y-m-d H:i', strtotime(order.actualDelivery)) }}
				{% else %}
				-
				{% endif %}
			</td>
		</tr>
		<tr>
			<td colspan="4">
				<b><font color="#000099">Ongkos Kirim</font></b>
				<br>
				{% if order.shippingCost %}Rp. {{ number_format(order.shippingCost) }}{% else %}-{% endif %}
			</td>
		</tr>
		<tr>
			<td colspan="4">
				<b><font color="#000099">Items</font></b>
			</td>
		</tr>
		{% for item in order.orderProducts %}
		<tr>
			<td colspan="2">
				<b>{{ item.name }}</b><br>
				{{ item.quantity }} x Rp. {{ number_format(item.price) }} @ {{ item.stockUnit }}
			</td>
			<td colspan="2"><b>Rp. {{ number_format(item.quantity * item.price) }}</b></td>
		</tr>
		{% endfor %}
		<tr>
			<td colspan="4">
				<b><font color="#000099">Catatan Tambahan</font></b><br>
				{{ order.note | default('-') }}
			</td>
		</tr>
	</table>
	</div>
</div>
</div>
