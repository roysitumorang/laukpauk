<div class="d-flex flex-wrap align-items-center justify-content-between gap-2 mb-3">
	<h1 class="page-title mb-0"><a href="/admin/coupons/{{ coupon.id }}/update">Update Kupon #{{ coupon.id }}</a></h1>
	<nav aria-label="breadcrumb">
		<ol class="breadcrumb">
			<li class="breadcrumb-item"><a aria-label="Dashboard" href="/admin"><i class="fa-solid fa-house"></i></a></li>
			<li class="breadcrumb-item"><a href="/admin/coupons">Kupon</a></li>
			<li class="breadcrumb-item"><a href="/admin/coupons/{{ coupon.id }}">Detail Kupon #{{ coupon.id }}</a></li>
			<li class="breadcrumb-item"><a href="/admin/coupons/{{ coupon.id }}/update">Update Kupon #{{ coupon.id }}</a></li>
		</ol>
	</nav>
</div>
<div class="card">
<div class="card-header">
	<h2 class="card-title h6 mb-0">Update Kupon #{{ coupon.id }}</h2>
</div>
<div class="card-body">
		{{ partial('partials/form_coupon', ['action': '/admin/coupons/' ~ coupon.id ~ '/update', 'discountTypes': discountTypes, 'usageTypes': usageTypes]) }}
	</div>
</div>
